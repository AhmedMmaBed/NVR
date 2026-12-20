import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:path_provider/path_provider.dart';

import '../../app/theme.dart';
import '../../core/l10n.dart';
import '../../core/providers.dart';
import '../../widgets/camera_video.dart';

/// One camera on the main stream, with pinch-to-zoom, sound and
/// snapshot. Landscape is allowed here only.
class FullscreenScreen extends ConsumerStatefulWidget {
  const FullscreenScreen({super.key, required this.cameraKey});
  final String cameraKey;
  @override
  ConsumerState<FullscreenScreen> createState() => _FullscreenState();
}

class _FullscreenState extends ConsumerState<FullscreenScreen> {
  bool _muted = true, _main = true, _chrome = true;
  CameraVideoHandle? _h;
  late final Covered _covered;

  @override
  void initState() {
    super.initState();
    final cellular = ref.read(cellularProvider).value ?? false;
    _main = ref.read(settingsProvider).useMain(tiles: 1, cellular: cellular);
    SystemChrome.setPreferredOrientations(DeviceOrientation.values);
    _covered = ref.read(coveredProvider.notifier);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _covered.push();
      ref.read(recentProvider.notifier).touch(widget.cameraKey);
    });
  }

  @override
  void dispose() {
    Future.microtask(_covered.pop);
    SystemChrome.setPreferredOrientations([DeviceOrientation.portraitUp]);
    SystemChrome.setEnabledSystemUIMode(SystemUiMode.edgeToEdge);
    super.dispose();
  }

  Future<void> _snapshot() async {
    final bytes = await _h?.snapshot();
    if (bytes == null || !mounted) return;
    final dir = Directory('${(await getApplicationDocumentsDirectory()).path}/snapshots');
    await dir.create(recursive: true);
    final ts = DateTime.now().toIso8601String().replaceAll(RegExp(r'[:.]'), '-');
    final f = File('${dir.path}/snapshot-$ts.jpg');
    await f.writeAsBytes(bytes);
    if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('${context.t('saved')} ${f.path}')));
  }

  @override
  Widget build(BuildContext context) {
    final r = ref.watch(camRefProvider(widget.cameraKey));
    final landscape = MediaQuery.orientationOf(context) == Orientation.landscape;
    SystemChrome.setEnabledSystemUIMode(landscape ? SystemUiMode.immersiveSticky : SystemUiMode.edgeToEdge);
    if (r == null) return Scaffold(appBar: AppBar());
    final video = GestureDetector(
      onTap: () => setState(() => _chrome = !_chrome),
      child: InteractiveViewer(
        maxScale: 6,
        child: CameraVideo(
          key: ValueKey('fs/$_main'),
          device: r.device,
          camera: r.camera,
          source: VideoSource.live(main: _main),
          muted: _muted,
          controllerOut: (h) => _h = h,
        ),
      ),
    );
    final bar = Container(
      color: Onz.panel,
      child: SafeArea(
        top: false,
        child: Row(mainAxisAlignment: MainAxisAlignment.spaceEvenly, children: [
          IconButton(tooltip: context.t(_muted ? 'unmute' : 'mute'), icon: Icon(_muted ? Icons.volume_off : Icons.volume_up), onPressed: () => setState(() => _muted = !_muted)),
          IconButton(tooltip: context.t('snapshot'), icon: const Icon(Icons.photo_camera_outlined), onPressed: _snapshot),
          TextButton(onPressed: () => setState(() => _main = !_main), child: Text(_main ? 'HD' : 'SD', style: const TextStyle(color: Onz.primary, fontWeight: FontWeight.w600))),
          IconButton(tooltip: context.t('playback'), icon: const Icon(Icons.history), onPressed: () => context.go('/playback?cam=${Uri.encodeQueryComponent(widget.cameraKey)}')),
          IconButton(tooltip: context.t('ptzNo'), icon: const Icon(Icons.control_camera, color: Onz.border), onPressed: () {
            ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(context.t('ptzNo'))));
          }),
        ]),
      ),
    );
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: landscape && !_chrome ? null : AppBar(backgroundColor: Colors.black, title: Text(r.camera.name)),
      body: landscape
          ? Stack(children: [Positioned.fill(child: video), if (_chrome) Align(alignment: Alignment.bottomCenter, child: bar)])
          : Column(children: [AspectRatio(aspectRatio: 16 / 9, child: video), bar, const Spacer()]),
    );
  }
}
