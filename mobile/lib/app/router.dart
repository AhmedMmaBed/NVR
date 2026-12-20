import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../core/l10n.dart';
import '../core/providers.dart';
import '../features/dashboard/dashboard_screen.dart';
import '../features/devices/device_detail_screen.dart';
import '../features/devices/device_form_screen.dart';
import '../features/devices/devices_screen.dart';
import '../features/live_view/fullscreen_screen.dart';
import '../features/live_view/live_screen.dart';
import '../features/playback/playback_screen.dart';
import '../features/settings/settings_screen.dart';

final routerProvider = Provider<GoRouter>((ref) => GoRouter(
      initialLocation: '/home',
      routes: [
        StatefulShellRoute.indexedStack(
          builder: (c, s, shell) => _Shell(shell: shell),
          branches: [
            StatefulShellBranch(routes: [GoRoute(path: '/home', builder: (c, s) => const DashboardScreen())]),
            StatefulShellBranch(routes: [
              GoRoute(path: '/devices', builder: (c, s) => const DevicesScreen(), routes: [
                GoRoute(path: 'add', builder: (c, s) => const DeviceFormScreen()),
                GoRoute(path: ':id', builder: (c, s) => DeviceDetailScreen(id: s.pathParameters['id']!), routes: [
                  GoRoute(path: 'edit', builder: (c, s) => DeviceFormScreen(id: s.pathParameters['id'])),
                ]),
              ]),
            ]),
            StatefulShellBranch(routes: [GoRoute(path: '/live', builder: (c, s) => const LiveScreen())]),
            StatefulShellBranch(routes: [
              GoRoute(path: '/playback', builder: (c, s) => PlaybackScreen(cameraKey: s.uri.queryParameters['cam'])),
            ]),
            StatefulShellBranch(routes: [GoRoute(path: '/settings', builder: (c, s) => const SettingsScreen())]),
          ],
        ),
        GoRoute(path: '/view', builder: (c, s) => FullscreenScreen(cameraKey: s.uri.queryParameters['cam']!)),
      ],
    ));

class _Shell extends ConsumerWidget {
  const _Shell({required this.shell});
  final StatefulNavigationShell shell;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    if (ref.read(activeTabProvider) != shell.currentIndex) {
      Future.microtask(() => ref.read(activeTabProvider.notifier).set(shell.currentIndex));
    }
    return Scaffold(
      body: shell,
      bottomNavigationBar: NavigationBar(
        selectedIndex: shell.currentIndex,
        onDestinationSelected: (i) => shell.goBranch(i, initialLocation: i == shell.currentIndex),
        destinations: [
          NavigationDestination(icon: const Icon(Icons.space_dashboard_outlined), label: context.t('home')),
          NavigationDestination(icon: const Icon(Icons.dns_outlined), label: context.t('devices')),
          NavigationDestination(icon: const Icon(Icons.videocam_outlined), label: context.t('live')),
          NavigationDestination(icon: const Icon(Icons.history), label: context.t('playback')),
          NavigationDestination(icon: const Icon(Icons.settings_outlined), label: context.t('settings')),
        ],
      ),
    );
  }
}
