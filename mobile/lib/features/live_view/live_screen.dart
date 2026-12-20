import 'dart:math';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../app/theme.dart';
import '../../core/l10n.dart';
import '../../core/providers.dart';
import '../../widgets/camera_picker.dart';
import '../../widgets/camera_video.dart';

/// Live grid: 1, 4, 9 or 16 tiles (capped by the "max cameras" setting).
/// Tiles use the sub stream; only the visible page is decoded, and
/// nothing is decoded while another tab is open.
class LiveScreen extends ConsumerWidget {
  const LiveScreen({super.key});

  static const layouts = [1, 4, 9, 16];

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final view = ref.watch(liveViewProvider);
    final active = ref.watch(activeTabProvider) == 2 && ref.watch(coveredProvider) == 0;
    final s = ref.watch(settingsProvider);
    final cellular = ref.watch(cellularProvider).value ?? false;
    final n = ref.read(liveViewProvider.notifier);
    final tiles = min(view.tiles, s.maxStreams);
    final cols = sqrt(tiles).round();
    final visible = view.copyWith(tiles: tiles).visible;
    final useMain = s.useMain(tiles: tiles, cellular: cellular);

    return Scaffold(
      appBar: AppBar(
        title: Text(context.t('live')),
        actions: [
          for (final l in layouts.where((l) => l <= s.maxStreams))
            IconButton(
              tooltip: '${context.t('layout')} $l',
              onPressed: () => n.setTiles(l),
              icon: Icon(switch (l) { 1 => Icons.crop_square, 4 => Icons.grid_view, 9 => Icons.apps, _ => Icons.view_comfy },
                  color: l == tiles ? Onz.primary : Onz.text2, size: 22),
            ),
        ],
      ),
      body: Column(children: [
        Expanded(
          child: OrientationBuilder(builder: (c, o) {
            return GridView.builder(
              physics: const NeverScrollableScrollPhysics(),
              padding: EdgeInsets.zero,
              itemCount: tiles,
              gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                crossAxisCount: cols,
                mainAxisSpacing: 1,
                crossAxisSpacing: 1,
                childAspectRatio: 16 / 9,
              ),
              itemBuilder: (c, i) {
                final key = visible[i];
                final r = key == null || key.isEmpty ? null : ref.watch(camRefProvider(key));
                if (r == null) {
                  return InkWell(
                    onTap: () async {
                      final k = await pickCamera(context);
                      if (k != null) n.put(i, k);
                    },
                    child: Container(
                      color: Onz.panel,
                      child: Center(child: Column(mainAxisSize: MainAxisSize.min, children: [
                        const Icon(Icons.add, color: Onz.text2),
                        if (tiles <= 4) Text(context.t('addToView'), style: const TextStyle(fontSize: 11, color: Onz.text2)),
                      ])),
                    ),
                  );
                }
                return GestureDetector(
                  onTap: () {
                    ref.read(recentProvider.notifier).touch(key!);
                    context.push('/view?cam=${Uri.encodeQueryComponent(key)}');
                  },
                  onLongPress: () => n.removeAt(i),
                  child: active
                      ? CameraVideo(
                          key: ValueKey('$key/$useMain'),
                          device: r.device,
                          camera: r.camera,
                          source: VideoSource.live(main: useMain),
                        )
                      : Container(color: Colors.black),
                );
              },
            );
          }),
        ),
        if (view.copyWith(tiles: tiles).pages > 1)
          Container(
            color: Onz.panel,
            child: Row(mainAxisAlignment: MainAxisAlignment.center, children: [
              IconButton(icon: const Icon(Icons.chevron_left), onPressed: view.page > 0 ? () => n.setPage(view.page - 1) : null),
              Text('${view.page + 1} / ${view.copyWith(tiles: tiles).pages}', style: const TextStyle(fontSize: 12)),
              IconButton(
                  icon: const Icon(Icons.chevron_right),
                  onPressed: view.page < view.copyWith(tiles: tiles).pages - 1 ? () => n.setPage(view.page + 1) : null),
            ]),
          ),
      ]),
    );
  }
}
