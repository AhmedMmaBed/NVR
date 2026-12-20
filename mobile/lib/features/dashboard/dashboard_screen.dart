import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../app/theme.dart';
import '../../core/l10n.dart';
import '../../core/providers.dart';
import '../../widgets/common.dart';

class DashboardScreen extends ConsumerWidget {
  const DashboardScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final devices = ref.watch(devicesProvider);
    final cams = ref.watch(allCamerasProvider);
    final fav = ref.watch(favoritesProvider);
    final recent = ref.watch(recentProvider);
    final online = cams.where((c) => c.online).length;
    var devOk = 0;
    for (final d in devices) {
      final r = ref.watch(camerasProvider(d.id));
      if (r.hasValue && r.value!.error == null) devOk++;
    }
    final favCams = cams.where((c) => fav.contains(c.key)).toList();
    final recentCams = [for (final k in recent) ...cams.where((c) => c.key == k)];

    return Scaffold(
      appBar: AppBar(title: Row(children: [
        Image.asset('assets/logo.png', height: 22, errorBuilder: (_, _, _) => const SizedBox()),
        const SizedBox(width: 8),
        const Text('Onz '),
        const Text('View', style: TextStyle(color: Onz.primary)),
      ])),
      body: RefreshIndicator(
        color: Onz.primary,
        onRefresh: () async {
          for (final d in devices) {
            ref.invalidate(camerasProvider(d.id));
          }
        },
        child: ListView(children: [
          if (devices.isEmpty) ...[
            Banner2(context.t('localMode')),
            Padding(
              padding: const EdgeInsets.all(16),
              child: Column(children: [
                Text(context.t('noDevices'), textAlign: TextAlign.center, style: const TextStyle(color: Onz.text2)),
                const SizedBox(height: 12),
                FilledButton.icon(onPressed: () => context.go('/devices/add'), icon: const Icon(Icons.add), label: Text(context.t('addDevice'))),
              ]),
            ),
          ],
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 0),
            child: GridView.count(
              crossAxisCount: 2,
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              mainAxisSpacing: 8,
              crossAxisSpacing: 8,
              childAspectRatio: 2.1,
              children: [
                _Stat(label: context.t('totalCams'), value: '${cams.length}'),
                _Stat(label: context.t('online'), value: '$online', color: Onz.online),
                _Stat(label: context.t('offline'), value: '${cams.length - online}', color: cams.length - online > 0 ? Onz.error : null),
                _Stat(label: context.t('nvrs'), value: '$devOk/${devices.length}', color: devOk < devices.length ? Onz.warn : null),
              ],
            ),
          ),
          SectionTitle(context.t('favorites'),
              trailing: favCams.isEmpty
                  ? null
                  : TextButton(
                      onPressed: () {
                        ref.read(liveViewProvider.notifier).show(favCams.map((c) => c.key).toList());
                        context.go('/live');
                      },
                      child: Text(context.t('liveAll')))),
          if (favCams.isEmpty)
            Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: Text(context.t('noFav'), style: const TextStyle(color: Onz.text2, fontSize: 12))),
          for (final c in favCams) _CamRow(camKey: c.key),
          if (recentCams.isNotEmpty) SectionTitle(context.t('recent')),
          for (final c in recentCams.take(6)) _CamRow(camKey: c.key),
          const SizedBox(height: 24),
        ]),
      ),
    );
  }
}

class _Stat extends StatelessWidget {
  const _Stat({required this.label, required this.value, this.color});
  final String label, value;
  final Color? color;
  @override
  Widget build(BuildContext context) => Card(
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisAlignment: MainAxisAlignment.center, children: [
            Text(value, style: TextStyle(fontSize: 28, fontWeight: FontWeight.w700, color: color ?? Onz.text, height: 1.1)),
            Text(label, style: const TextStyle(fontSize: 12, color: Onz.text2)),
          ]),
        ),
      );
}

class _CamRow extends ConsumerWidget {
  const _CamRow({required this.camKey});
  final String camKey;
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final r = ref.watch(camRefProvider(camKey));
    if (r == null) return const SizedBox();
    return ListTile(
      leading: StatusDot(r.camera.online),
      title: Text(r.camera.name, style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w500)),
      subtitle: Text(r.device.name, style: const TextStyle(fontSize: 11, color: Onz.text2)),
      trailing: IconButton(
        tooltip: context.t('playback'),
        icon: const Icon(Icons.history, size: 20),
        onPressed: () => context.go('/playback?cam=${Uri.encodeQueryComponent(camKey)}'),
      ),
      onTap: () => context.push('/view?cam=${Uri.encodeQueryComponent(camKey)}'),
    );
  }
}
