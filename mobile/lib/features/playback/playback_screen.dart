import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';

import '../../app/theme.dart';
import '../../core/hik/models.dart';
import '../../core/l10n.dart';
import '../../core/providers.dart';
import '../../widgets/camera_picker.dart';
import '../../widgets/camera_video.dart';
import '../../widgets/common.dart';
import 'timeline.dart';

/// Recordings stay on the NVR: this screen searches them over ISAPI and
/// plays them over RTSP from the chosen moment. Nothing is stored.
class PlaybackScreen extends ConsumerStatefulWidget {
  const PlaybackScreen({super.key, this.cameraKey});
  final String? cameraKey;
  @override
  ConsumerState<PlaybackScreen> createState() => _PlaybackState();
}

class _PlaybackState extends ConsumerState<PlaybackScreen> {
  String? _cam;
  DateTime _day = DateTime.now();
  List<Segment> _segs = const [];
  bool _searching = false;
  HikError? _err;
  DateTime? _start, _pos;
  CameraVideoHandle? _h;
  bool _playing = true;

  @override
  void initState() {
    super.initState();
    _cam = widget.cameraKey;
    if (_cam != null) WidgetsBinding.instance.addPostFrameCallback((_) => _search());
  }

  @override
  void didUpdateWidget(PlaybackScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.cameraKey != null && widget.cameraKey != oldWidget.cameraKey) {
      _cam = widget.cameraKey;
      _search();
    }
  }

  DateTime get _dayStart => DateTime(_day.year, _day.month, _day.day).toUtc();

  Future<void> _search() async {
    final r = _cam == null ? null : ref.read(camRefProvider(_cam!));
    if (r == null) return;
    setState(() {
      _searching = true;
      _err = null;
      _segs = const [];
      _start = null;
      _pos = null;
    });
    final c = await openClient(ref.read(storeProvider), r.device);
    try {
      final off = await ref.read(offsetProvider(r.device.id).future);
      final segs = await c.search(r.camera.track, _dayStart, _dayStart.add(const Duration(days: 1)), off);
      if (!mounted) return;
      setState(() => _segs = segs);
      if (segs.isNotEmpty) {
        // Start near the end of the day's last span: the most recent footage.
        final last = segs.last;
        final t = last.end.subtract(const Duration(minutes: 5));
        _seek(t.isBefore(last.start) ? last.start : t);
      }
    } on HikError catch (e) {
      if (mounted) setState(() => _err = e);
    } finally {
      c.close();
      if (mounted) setState(() => _searching = false);
    }
  }

  void _seek(DateTime t) {
    final s = snapToRecording(_segs, t);
    if (s == null) return;
    setState(() {
      _start = s;
      _pos = s;
      _playing = true;
    });
  }

  Future<void> _pickDay() async {
    final d = await showDatePicker(context: context, initialDate: _day, firstDate: DateTime(2015), lastDate: DateTime.now());
    if (d != null) {
      _day = d;
      _search();
    }
  }

  @override
  Widget build(BuildContext context) {
    final active = ref.watch(activeTabProvider) == 3 && ref.watch(coveredProvider) == 0;
    final r = _cam == null ? null : ref.watch(camRefProvider(_cam!));
    final loc = Localizations.localeOf(context).toLanguageTag();
    final tf = DateFormat('HH:mm:ss', 'en');
    return Scaffold(
      appBar: AppBar(title: Text(r?.camera.name ?? context.t('playback')), actions: [
        IconButton(
          tooltip: context.t('pickCam'),
          icon: const Icon(Icons.videocam_outlined),
          onPressed: () async {
            final k = await pickCamera(context);
            if (k != null) {
              _cam = k;
              _search();
            }
          },
        ),
      ]),
      body: r == null
          ? Center(
              child: OutlinedButton.icon(
                icon: const Icon(Icons.videocam_outlined),
                label: Text(context.t('pickCam')),
                onPressed: () async {
                  final k = await pickCamera(context);
                  if (k != null) {
                    _cam = k;
                    _search();
                  }
                },
              ),
            )
          : Column(children: [
              AspectRatio(
                aspectRatio: 16 / 9,
                child: _start != null && active
                    ? CameraVideo(
                        key: ValueKey('pb/${r.camera.key}/${_start!.millisecondsSinceEpoch}'),
                        device: r.device,
                        camera: r.camera,
                        source: VideoSource.playback(_start!),
                        onPosition: (t) {
                          if (_pos == null || t.difference(_pos!).inMilliseconds.abs() >= 900) setState(() => _pos = t);
                        },
                        controllerOut: (h) => _h = h,
                      )
                    : Container(
                        color: Colors.black,
                        alignment: Alignment.center,
                        child: _searching
                            ? Text(context.t('searching'), style: const TextStyle(color: Onz.text2, fontSize: 12))
                            : Text(_err != null ? errText(context, _err) : (_segs.isEmpty ? context.t('noRec') : ''),
                                style: TextStyle(color: _err != null ? Onz.error : Onz.text2, fontSize: 12)),
                      ),
              ),
              Container(
                color: Onz.panel,
                padding: const EdgeInsets.symmetric(horizontal: 4),
                child: Row(children: [
                  TextButton.icon(
                    onPressed: _pickDay,
                    icon: const Icon(Icons.calendar_today, size: 16),
                    label: Text(DateFormat.yMMMd(loc).format(_day)),
                  ),
                  const Spacer(),
                  Text(_pos == null ? '--:--:--' : tf.format(_pos!.toLocal()), style: const TextStyle(fontSize: 12, fontFeatures: [FontFeature.tabularFigures()])),
                  IconButton(icon: const Icon(Icons.replay_30), onPressed: _pos == null ? null : () => _seek(_pos!.subtract(const Duration(seconds: 30)))),
                  IconButton(
                    icon: Icon(_playing ? Icons.pause : Icons.play_arrow),
                    onPressed: _h == null
                        ? null
                        : () async {
                            await _h!.playOrPause();
                            setState(() => _playing = !_playing);
                          },
                  ),
                  IconButton(icon: const Icon(Icons.forward_30), onPressed: _pos == null ? null : () => _seek(_pos!.add(const Duration(seconds: 30)))),
                ]),
              ),
              if (_searching) const LinearProgressIndicator(color: Onz.primary, minHeight: 2),
              Padding(
                padding: const EdgeInsets.fromLTRB(12, 12, 12, 0),
                child: DayTimeline(dayStart: _dayStart, segments: _segs, cursor: _pos, onSeek: _seek),
              ),
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 12),
                child: Row(children: [
                  Container(width: 10, height: 10, color: Onz.online),
                  const SizedBox(width: 6),
                  Text(context.t('playback'), style: const TextStyle(fontSize: 11, color: Onz.text2)),
                  const Spacer(),
                  Text(context.t('speedNo'), style: const TextStyle(fontSize: 11, color: Onz.text2)),
                ]),
              ),
              if (_err != null) Banner2('${errText(context, _err)} — ${_err!.message}', color: Onz.error),
            ]),
    );
  }
}
