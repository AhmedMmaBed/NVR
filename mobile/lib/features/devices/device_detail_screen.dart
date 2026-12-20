import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../app/theme.dart';
import '../../core/hik/models.dart';
import '../../core/l10n.dart';
import '../../core/net.dart';
import '../../core/providers.dart';
import '../../widgets/common.dart';

/// A recorder and its cameras. The list is lazily built, so a device
/// with hundreds of channels scrolls without building every row.
class DeviceDetailScreen extends ConsumerStatefulWidget {
  const DeviceDetailScreen({super.key, required this.id});
  final String id;
  @override
  ConsumerState<DeviceDetailScreen> createState() => _DeviceDetailState();
}

class _DeviceDetailState extends ConsumerState<DeviceDetailScreen> {
  String _q = '';
  final _sel = <String>{};

  @override
  Widget build(BuildContext context) {
    final d = deviceById(ref.watch(devicesProvider), widget.id);
    if (d == null) return Scaffold(appBar: AppBar());
    final r = ref.watch(camerasProvider(d.id));
    final fav = ref.watch(favoritesProvider);
    final list = r.value;
    final q = _q.toLowerCase();
    final cams = (list?.cameras ?? const <Camera>[])
        .where((c) => q.isEmpty || c.name.toLowerCase().contains(q) || c.ip.contains(q) || c.channelId == q)
        .toList();

    void openLive(List<String> keys) {
      ref.read(liveViewProvider.notifier).show(keys);
      context.go('/live');
    }

    return Scaffold(
      appBar: AppBar(
        title: Text(_sel.isEmpty ? d.name : '${_sel.length}'),
        leading: _sel.isEmpty ? null : IconButton(icon: const Icon(Icons.close), onPressed: () => setState(_sel.clear)),
        actions: [
          if (_sel.isNotEmpty)
            IconButton(tooltip: context.t('liveAll'), icon: const Icon(Icons.grid_view), onPressed: () => openLive(_sel.toList()))
          else ...[
            IconButton(tooltip: context.t('refresh'), icon: const Icon(Icons.refresh), onPressed: () => ref.invalidate(camerasProvider(d.id))),
            IconButton(tooltip: context.t('editDevice'), icon: const Icon(Icons.edit_outlined), onPressed: () => context.go('/devices/${d.id}/edit')),
          ],
        ],
      ),
      floatingActionButton: cams.isEmpty || _sel.isNotEmpty
          ? null
          : FloatingActionButton.extended(
              backgroundColor: Onz.primary,
              foregroundColor: Colors.black,
              onPressed: () => openLive(cams.where((c) => c.online).map((c) => c.key).toList()),
              icon: const Icon(Icons.grid_view),
              label: Text(context.t('liveAll')),
            ),
      body: Column(children: [
        _Info(d),
        if (list?.fromCache == true) Banner2('${errText(context, list!.error)} — ${context.t('fromCache')}'),
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 10, 12, 6),
          child: TextField(
            onChanged: (v) => setState(() => _q = v.trim()),
            decoration: InputDecoration(prefixIcon: const Icon(Icons.search, size: 18), hintText: context.t('search')),
          ),
        ),
        if (r.isLoading && list == null) const LinearProgressIndicator(color: Onz.primary, minHeight: 2),
        Expanded(
          child: ListView.builder(
            itemCount: cams.length,
            itemExtent: 56,
            padding: const EdgeInsets.only(bottom: 88),
            itemBuilder: (c, i) {
              final cam = cams[i];
              final selected = _sel.contains(cam.key);
              return ListTile(
                selected: selected,
                selectedTileColor: Onz.primary.withValues(alpha: .10),
                leading: SizedBox(width: 44, child: Row(children: [
                  StatusDot(cam.online),
                  const SizedBox(width: 6),
                  Text('D${cam.channelId}', style: const TextStyle(fontSize: 12, color: Onz.text2)),
                ])),
                title: Text(cam.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w500)),
                subtitle: Text([if (cam.ip.isNotEmpty) cam.ip, if (cam.model.isNotEmpty) cam.model].join(' · '),
                    style: const TextStyle(fontSize: 11, color: Onz.text2)),
                trailing: Row(mainAxisSize: MainAxisSize.min, children: [
                  IconButton(
                    tooltip: context.t('playback'),
                    icon: const Icon(Icons.history, size: 20),
                    onPressed: () => context.go('/playback?cam=${Uri.encodeQueryComponent(cam.key)}'),
                  ),
                  IconButton(
                    tooltip: context.t('favorites'),
                    icon: Icon(fav.contains(cam.key) ? Icons.star : Icons.star_border, size: 20,
                        color: fav.contains(cam.key) ? Onz.primary : Onz.text2),
                    onPressed: () => ref.read(favoritesProvider.notifier).toggle(cam.key),
                  ),
                ]),
                onLongPress: () => setState(() => selected ? _sel.remove(cam.key) : _sel.add(cam.key)),
                onTap: () {
                  if (_sel.isNotEmpty) {
                    setState(() => selected ? _sel.remove(cam.key) : _sel.add(cam.key));
                  } else {
                    context.push('/view?cam=${Uri.encodeQueryComponent(cam.key)}');
                  }
                },
              );
            },
          ),
        ),
      ]),
    );
  }
}

class _Info extends StatelessWidget {
  const _Info(this.d);
  final Device d;
  @override
  Widget build(BuildContext context) {
    Widget kv(String k, String v) => v.isEmpty
        ? const SizedBox()
        : Padding(
            padding: const EdgeInsetsDirectional.only(end: 16, top: 2),
            child: Text.rich(TextSpan(children: [
              TextSpan(text: '${context.t(k)}: ', style: const TextStyle(color: Onz.text2)),
              TextSpan(text: v),
            ]), style: const TextStyle(fontSize: 12)),
          );
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
      decoration: const BoxDecoration(color: Onz.panel, border: Border(bottom: BorderSide(color: Onz.border))),
      child: Wrap(children: [
        kv('host', '${d.host}:${d.httpPort}'),
        kv('conn', context.t('t.${classifyHost(d.host)}') + (d.https ? ' · HTTPS' : '')),
        kv('model', d.model),
        kv('serial', d.serial),
        kv('firmware', d.firmware),
        if (d.https && d.certSha256.isNotEmpty) kv('cert', '${d.certSha256.substring(0, 16)}…'),
      ]),
    );
  }
}
