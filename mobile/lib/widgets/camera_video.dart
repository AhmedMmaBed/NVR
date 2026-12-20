import 'dart:async';
import 'dart:typed_data';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:media_kit/media_kit.dart';
import 'package:media_kit_video/media_kit_video.dart';

import '../app/theme.dart';
import '../core/hik/isapi.dart';
import '../core/hik/models.dart';
import '../core/l10n.dart';
import '../core/net.dart';
import '../core/providers.dart';

enum VideoState { loading, playing, reconnecting, failed }

/// What the tile plays: a live stream, or a recording from [start].
class VideoSource {
  const VideoSource.live({required this.main}) : start = null;
  const VideoSource.playback(DateTime this.start) : main = true;
  final bool main;
  final DateTime? start;
  bool get isLive => start == null;
}

/// One native mpv player for one camera. It owns its decoder: created
/// when the tile appears, stopped when the app goes to the background,
/// released when the tile goes away, so hidden video is never decoded.
class CameraVideo extends ConsumerStatefulWidget {
  const CameraVideo({
    super.key,
    required this.device,
    required this.camera,
    required this.source,
    this.muted = true,
    this.overlay = true,
    this.fit = BoxFit.contain,
    this.onPosition,
    this.controllerOut,
  });

  final Device device;
  final Camera camera;
  final VideoSource source;
  final bool muted, overlay;
  final BoxFit fit;

  /// Playback: wall-clock position (UTC) as it advances.
  final ValueChanged<DateTime>? onPosition;

  /// Gives the parent a handle for snapshot / pause.
  final ValueChanged<CameraVideoHandle>? controllerOut;

  @override
  ConsumerState<CameraVideo> createState() => CameraVideoState();
}

class CameraVideoHandle {
  CameraVideoHandle(this._s);
  final CameraVideoState _s;
  Future<Uint8List?> snapshot() => _s._player?.screenshot() ?? Future.value(null);
  Future<void> playOrPause() async => _s._player?.playOrPause();
  bool get playing => _s._player?.state.playing ?? false;
}

class CameraVideoState extends ConsumerState<CameraVideo> with WidgetsBindingObserver {
  Player? _player;
  VideoController? _video;
  final _subs = <StreamSubscription>[];
  VideoState _state = VideoState.loading;
  int? _w, _h;
  int _attempt = 0;
  Timer? _retry, _stall;
  bool _paused = false;
  Duration _offset = Duration.zero;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _start();
  }

  @override
  void didUpdateWidget(CameraVideo oldWidget) {
    super.didUpdateWidget(oldWidget);
    final old = oldWidget;
    if (old.camera.key != widget.camera.key || old.source.main != widget.source.main || old.source.start != widget.source.start) {
      _stop();
      _attempt = 0;
      _start();
    } else if (old.muted != widget.muted) {
      _player?.setVolume(widget.muted ? 0 : 100);
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final s = state;
    if (s == AppLifecycleState.paused || s == AppLifecycleState.hidden) {
      if (!_paused) {
        _paused = true;
        _stop();
      }
    } else if (s == AppLifecycleState.resumed && _paused) {
      _paused = false;
      _attempt = 0;
      _start();
    }
  }

  Future<void> _start() async {
    if (!mounted) return;
    setState(() {
      _state = _attempt == 0 ? VideoState.loading : VideoState.reconnecting;
      _w = _h = null;
    });
    final store = ref.read(storeProvider);
    final hw = ref.read(settingsProvider).hwDecode;
    final pw = await store.password(widget.device.id);
    final src = widget.source;
    String url;
    if (src.isLive) {
      final id = src.main ? widget.camera.mainStream : (widget.camera.subStream ?? widget.camera.mainStream);
      url = RtspUrls.live(widget.device, pw, id);
    } else {
      _offset = await ref.read(offsetProvider(widget.device.id).future).catchError((_) => Duration.zero);
      url = RtspUrls.playback(widget.device, pw, widget.camera.track, src.start!, _offset);
    }
    if (!mounted || _paused) return;
    final p = Player(
      configuration: PlayerConfiguration(
        bufferSize: src.isLive ? 4 * 1024 * 1024 : 16 * 1024 * 1024,
        logLevel: MPVLogLevel.error,
        protocolWhitelist: const ['rtsp', 'rtp', 'udp', 'tcp', 'tls', 'srtp'],
      ),
    );
    final native = p.platform;
    if (native is NativePlayer) {
      await native.setProperty('rtsp-transport', 'tcp');
      if (src.isLive) {
        await native.setProperty('profile', 'low-latency');
        await native.setProperty('cache', 'no');
      }
      // Drop late frames rather than fall behind on a weak phone.
      await native.setProperty('framedrop', 'decoder+vo');
    }
    final v = VideoController(p, configuration: VideoControllerConfiguration(enableHardwareAcceleration: hw));
    _subs
      ..add(p.stream.width.listen((w) => setState(() => _w = w)))
      ..add(p.stream.height.listen((h) => setState(() => _h = h)))
      ..add(p.stream.playing.listen((on) {
        if (on && mounted) setState(() => _state = VideoState.playing);
      }))
      ..add(p.stream.position.listen((pos) {
        _stall?.cancel();
        if (_state != VideoState.playing && pos > Duration.zero && mounted) {
          setState(() => _state = VideoState.playing);
          _attempt = 0;
        }
        if (!src.isLive && widget.onPosition != null) widget.onPosition!(src.start!.add(pos));
        // A live stream that stops advancing for 12 s is treated as dropped.
        if (src.isLive) _stall = Timer(const Duration(seconds: 12), () => _fail('stream stopped'));
      }))
      ..add(p.stream.error.listen((e) => _fail(e)))
      ..add(p.stream.completed.listen((done) {
        if (done && src.isLive) _fail('stream ended');
      }));
    _player = p;
    _video = v;
    await p.setVolume(widget.muted ? 0 : 100);
    await p.open(Media(url));
    widget.controllerOut?.call(CameraVideoHandle(this));
    if (mounted) setState(() {});
  }

  /// Reconnect with backoff 2 s → 30 s. Recordings are retried a few
  /// times only; the user can seek again.
  void _fail(String why) {
    if (!mounted || _paused) return;
    _stop();
    _attempt++;
    if (!widget.source.isLive && _attempt > 3) {
      setState(() => _state = VideoState.failed);
      return;
    }
    final secs = [2, 4, 8, 15, 30][(_attempt - 1).clamp(0, 4)];
    setState(() => _state = VideoState.reconnecting);
    _retry = Timer(Duration(seconds: secs), _start);
  }

  void _stop() {
    _retry?.cancel();
    _stall?.cancel();
    for (final s in _subs) {
      s.cancel();
    }
    _subs.clear();
    final p = _player;
    _player = null;
    _video = null;
    p?.dispose();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _stop();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final v = _video;
    return ColoredBox(
      color: Colors.black,
      child: Stack(fit: StackFit.expand, children: [
        if (v != null) Video(controller: v, controls: NoVideoControls, fit: widget.fit, fill: Colors.black),
        if (_state != VideoState.playing) Center(child: _status(context)),
        if (widget.overlay) _info(context),
      ]),
    );
  }

  Widget _status(BuildContext c) {
    final (icon, text, color) = switch (_state) {
      VideoState.loading => (null, c.t('loading'), Onz.text2),
      VideoState.reconnecting => (Icons.sync, c.t('reconnecting'), Onz.warn),
      VideoState.failed => (Icons.videocam_off_outlined, c.t('noSignal'), Onz.error),
      VideoState.playing => (null, '', Onz.text2),
    };
    return Column(mainAxisSize: MainAxisSize.min, children: [
      icon == null
          ? const SizedBox(width: 18, height: 18, child: CircularProgressIndicator(strokeWidth: 2, color: Onz.primary))
          : Icon(icon, color: color, size: 20),
      const SizedBox(height: 6),
      Text(text, style: TextStyle(color: color, fontSize: 11)),
    ]);
  }

  Widget _info(BuildContext c) {
    final type = classifyHost(widget.device.host);
    final res = _w != null && _h != null && _w! > 0 ? '$_w×$_h' : '';
    final dot = switch (_state) {
      VideoState.playing => Onz.online,
      VideoState.failed => Onz.error,
      _ => Onz.warn,
    };
    return Align(
      alignment: AlignmentDirectional.bottomStart,
      child: Container(
        width: double.infinity,
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 3),
        color: Colors.black.withValues(alpha: .55),
        child: Row(children: [
          Container(width: 6, height: 6, decoration: BoxDecoration(color: dot, shape: BoxShape.circle)),
          const SizedBox(width: 5),
          Expanded(
            child: Text(widget.camera.name, maxLines: 1, overflow: TextOverflow.ellipsis,
                style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w500, color: Onz.text)),
          ),
          Text('${res.isEmpty ? '' : '$res · '}${c.t('t.$type')}', style: const TextStyle(fontSize: 10, color: Onz.text2)),
        ]),
      ),
    );
  }
}
