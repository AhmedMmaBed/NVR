import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../app/theme.dart';
import '../../core/l10n.dart';
import '../../core/providers.dart';
import '../../core/settings.dart';
import '../../widgets/common.dart';

const appVersion = String.fromEnvironment('ONZ_VERSION', defaultValue: 'dev');

class SettingsScreen extends ConsumerWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final s = ref.watch(settingsProvider);
    final n = ref.read(settingsProvider.notifier);

    Widget choice<T>(String label, T value, Map<T, String> opts, ValueChanged<T> on) => ListTile(
          title: Text(label, style: const TextStyle(fontSize: 14)),
          trailing: DropdownButton<T>(
            value: value,
            underline: const SizedBox(),
            dropdownColor: Onz.panel,
            items: [for (final e in opts.entries) DropdownMenuItem(value: e.key, child: Text(e.value, style: const TextStyle(fontSize: 13)))],
            onChanged: (v) => v == null ? null : on(v),
          ),
        );

    final q = {for (final v in StreamQuality.values) v: context.t('q.${v.name}')};
    return Scaffold(
      appBar: AppBar(title: Text(context.t('settings'))),
      body: ListView(children: [
        choice<String>(context.t('language'), s.language, {'': context.t('system'), 'ar': 'العربية', 'en': 'English'},
            (v) => n.set(s.copyWith(language: v))),
        const Divider(),
        choice<StreamQuality>(context.t('wifiQ'), s.wifiQuality, q, (v) => n.set(s.copyWith(wifiQuality: v))),
        choice<StreamQuality>(context.t('cellQ'), s.cellularQuality, q, (v) => n.set(s.copyWith(cellularQuality: v))),
        choice<int>(context.t('maxStreams'), s.maxStreams, {4: '4', 9: '9', 16: '16'}, (v) => n.set(s.copyWith(maxStreams: v))),
        SwitchListTile(
          title: Text(context.t('hw'), style: const TextStyle(fontSize: 14)),
          value: s.hwDecode,
          activeThumbColor: Onz.primary,
          onChanged: (v) => n.set(s.copyWith(hwDecode: v)),
        ),
        SectionTitle(context.t('privacy')),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: Text(context.t('privacyText'), style: const TextStyle(fontSize: 12, color: Onz.text2, height: 1.5)),
        ),
        SectionTitle(context.t('about')),
        ListTile(title: const Text('Onz View'), subtitle: Text('$appVersion · ${context.t('localMode')}', style: const TextStyle(fontSize: 12, color: Onz.text2))),
        const SizedBox(height: 24),
      ]),
    );
  }
}
