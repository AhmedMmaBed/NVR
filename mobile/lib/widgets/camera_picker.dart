import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../app/theme.dart';
import '../core/hik/models.dart';
import '../core/l10n.dart';
import '../core/providers.dart';
import 'common.dart';

/// Searchable list of every known camera (saved lists, no network).
Future<String?> pickCamera(BuildContext context) => showModalBottomSheet<String>(
      context: context,
      isScrollControlled: true,
      backgroundColor: Onz.panel,
      shape: const RoundedRectangleBorder(),
      builder: (_) => const FractionallySizedBox(heightFactor: .85, child: _Picker()),
    );

class _Picker extends ConsumerStatefulWidget {
  const _Picker();
  @override
  ConsumerState<_Picker> createState() => _PickerState();
}

class _PickerState extends ConsumerState<_Picker> {
  String _q = '';
  @override
  Widget build(BuildContext context) {
    final devices = {for (final d in ref.watch(devicesProvider)) d.id: d.name};
    final q = _q.toLowerCase();
    final cams = ref
        .watch(allCamerasProvider)
        .where((c) => q.isEmpty || c.name.toLowerCase().contains(q) || (devices[c.deviceId] ?? '').toLowerCase().contains(q))
        .toList();
    return Column(children: [
      Padding(
        padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
        child: TextField(
          autofocus: false,
          onChanged: (v) => setState(() => _q = v.trim()),
          decoration: InputDecoration(prefixIcon: const Icon(Icons.search, size: 18), hintText: context.t('pickCam')),
        ),
      ),
      Expanded(
        child: ListView.builder(
          itemCount: cams.length,
          itemExtent: 52,
          itemBuilder: (c, i) {
            final Camera cam = cams[i];
            return ListTile(
              leading: StatusDot(cam.online),
              title: Text(cam.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w500)),
              subtitle: Text('${devices[cam.deviceId] ?? ''} · D${cam.channelId}', style: const TextStyle(fontSize: 11, color: Onz.text2)),
              onTap: () => Navigator.pop(context, cam.key),
            );
          },
        ),
      ),
    ]);
  }
}
