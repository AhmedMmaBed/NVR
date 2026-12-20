import 'package:material_ui/material_ui.dart';

/// Onz design tokens, the same values as the desktop (docs/DECISIONS.md).
class Onz {
  static const bg = Color(0xFF101010);
  static const panel = Color(0xFF1C1C1E);
  static const border = Color(0xFF333337);
  static const primary = Color(0xFFF59E0B);
  static const online = Color(0xFF22C55E);
  static const error = Color(0xFFEF4444);
  static const warn = Color(0xFFF97316);
  static const text = Color(0xFFF5F5F5);
  static const text2 = Color(0xFFA1A1AA);
}

ThemeData onzTheme() {
  const fonts = ['IBMPlexSansArabic'];
  final base = ThemeData(
    brightness: Brightness.dark,
    useMaterial3: true,
    fontFamily: 'Inter',
    fontFamilyFallback: fonts,
    scaffoldBackgroundColor: Onz.bg,
    colorScheme: const ColorScheme.dark(
      surface: Onz.bg,
      surfaceContainer: Onz.panel,
      surfaceContainerHigh: Onz.panel,
      primary: Onz.primary,
      onPrimary: Colors.black,
      secondary: Onz.primary,
      error: Onz.error,
      outline: Onz.border,
      outlineVariant: Onz.border,
      onSurface: Onz.text,
      onSurfaceVariant: Onz.text2,
    ),
  );
  OutlineInputBorder b(Color c) => OutlineInputBorder(borderRadius: BorderRadius.circular(4), borderSide: BorderSide(color: c));
  return base.copyWith(
    textTheme: base.textTheme.apply(bodyColor: Onz.text, displayColor: Onz.text, fontFamily: 'Inter', fontFamilyFallback: fonts),
    appBarTheme: const AppBarTheme(backgroundColor: Onz.bg, foregroundColor: Onz.text, elevation: 0, scrolledUnderElevation: 0,
        titleTextStyle: TextStyle(fontFamily: 'Inter', fontFamilyFallback: fonts, fontSize: 18, fontWeight: FontWeight.w600, color: Onz.text)),
    cardTheme: CardThemeData(color: Onz.panel, elevation: 0, margin: EdgeInsets.zero,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(4), side: const BorderSide(color: Onz.border))),
    dividerTheme: const DividerThemeData(color: Onz.border, space: 1, thickness: 1),
    navigationBarTheme: NavigationBarThemeData(
      backgroundColor: Onz.panel,
      indicatorColor: Onz.primary.withValues(alpha: .18),
      height: 64,
      labelTextStyle: WidgetStateProperty.all(const TextStyle(fontSize: 12, fontWeight: FontWeight.w500)),
      iconTheme: WidgetStateProperty.resolveWith((s) => IconThemeData(color: s.contains(WidgetState.selected) ? Onz.primary : Onz.text2)),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true, fillColor: Onz.panel, isDense: true,
      border: b(Onz.border), enabledBorder: b(Onz.border), focusedBorder: b(Onz.primary), errorBorder: b(Onz.error),
      labelStyle: const TextStyle(color: Onz.text2, fontSize: 13),
    ),
    filledButtonTheme: FilledButtonThemeData(style: FilledButton.styleFrom(
        backgroundColor: Onz.primary, foregroundColor: Colors.black, minimumSize: const Size(48, 44),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(4)),
        textStyle: const TextStyle(fontSize: 13, fontWeight: FontWeight.w500))),
    outlinedButtonTheme: OutlinedButtonThemeData(style: OutlinedButton.styleFrom(
        foregroundColor: Onz.text, side: const BorderSide(color: Onz.border), minimumSize: const Size(48, 44),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(4)))),
    listTileTheme: const ListTileThemeData(iconColor: Onz.text2, dense: true, minTileHeight: 48),
    snackBarTheme: const SnackBarThemeData(backgroundColor: Onz.panel, contentTextStyle: TextStyle(color: Onz.text)),
  );
}
