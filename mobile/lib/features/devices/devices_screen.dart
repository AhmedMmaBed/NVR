import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../app/theme.dart';
import '../../core/l10n.dart';
import '../../core/net.dart';
import '../../core/providers.dart';
import '../../widgets/common.dart';

class DevicesScreen extends ConsumerWidget {
  const DevicesScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final devices = ref.watch(devicesProvider);
    return Scaffold(
      appBar: AppBar(title: Text(context.t('devices')), actions: [
        IconButton(tooltip: context.t('addDevice'), icon: const Icon(Icons.add), onPressed: () => context.go('/devices/add')),
      ]),
      body: devices.isEmpty
          ? Center(child: Padding(padding: const EdgeInsets.all(24), child: Text(context.t('noDevices'), textAlign: TextAlign.center, style: const TextStyle(color: Onz.text2))))
          : ListView.separated(
              itemCount: devices.length,
              separatorBuilder: (_, _) => const Divider(),
              itemBuilder: (c, i) {
                final d = devices[i];
                final r = ref.watch(camerasProvider(d.id));
                final list = r.value;
                final ok = r.isLoading ? null : (list != null && list.error == null);
                final count = list?.cameras.length;
                final sub = [
                  '${d.host}:${d.httpPort}',
                  context.t('t.${classifyHost(d.host)}'),
                  if (count != null) '$count ${context.t('cameras')}',
                  if (list?.error != null) errText(context, list!.error),
                ].join(' · ');
                return ListTile(
                  leading: StatusDot(ok, size: 10),
                  title: Text(d.name, style: const TextStyle(fontSize: 14, fontWeight: FontWeight.w500)),
                  subtitle: Text(sub, style: TextStyle(fontSize: 12, color: list?.error != null ? Onz.error : Onz.text2)),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => context.go('/devices/${d.id}'),
                );
              },
            ),
    );
  }
}
