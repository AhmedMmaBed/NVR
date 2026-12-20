import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../core/providers.dart';
import 'router.dart';
import 'theme.dart';

class OnzApp extends ConsumerWidget {
  const OnzApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final lang = ref.watch(settingsProvider.select((s) => s.language));
    return MaterialApp.router(
      title: 'Onz View',
      debugShowCheckedModeBanner: false,
      theme: onzTheme(),
      darkTheme: onzTheme(),
      themeMode: ThemeMode.dark,
      locale: lang.isEmpty ? null : Locale(lang),
      supportedLocales: const [Locale('ar'), Locale('en')],
      // Material + Cupertino + Widgets delegates (RTL for Arabic).
      localizationsDelegates: GlobalMaterialLocalizations.delegates,
      routerConfig: ref.watch(routerProvider),
    );
  }
}
