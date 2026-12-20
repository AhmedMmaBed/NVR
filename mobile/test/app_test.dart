import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:onz_view/app/app.dart';
import 'package:onz_view/core/providers.dart';
import 'package:onz_view/core/storage/device_store.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  testWidgets('app starts in local mode and switches to Arabic RTL', (tester) async {
    SharedPreferences.setMockInitialValues({});
    final prefs = await SharedPreferences.getInstance();
    await tester.pumpWidget(ProviderScope(
      overrides: [
        prefsProvider.overrideWithValue(prefs),
        secretsProvider.overrideWithValue(MemorySecretStore()),
        cellularProvider.overrideWith((ref) => Stream.value(false)),
      ],
      child: const OnzApp(),
    ));
    await tester.pumpAndSettle();
    expect(find.textContaining('Local mode'), findsOneWidget);
    expect(find.text('Add device'), findsWidgets);

    await tester.tap(find.text('Settings'));
    await tester.pumpAndSettle();
    await tester.tap(find.byType(DropdownButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('العربية').last);
    await tester.pumpAndSettle();
    expect(find.text('الإعدادات'), findsWidgets);
    expect(Directionality.of(tester.element(find.text('الإعدادات').first)), TextDirection.rtl);

    await tester.tap(find.text('الأجهزة'));
    await tester.pumpAndSettle();
    await tester.tap(find.byIcon(Icons.add).first);
    await tester.pumpAndSettle();
    expect(find.text('اختبار وحفظ'), findsOneWidget);
  });
}
