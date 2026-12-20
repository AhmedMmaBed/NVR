import 'package:material_ui/material_ui.dart';

import '../../app/theme.dart';
import '../../core/hik/models.dart';

/// 24-hour bar for one day: recorded spans in green, the play head in
/// orange. Tap or drag to pick a moment.
class DayTimeline extends StatelessWidget {
  const DayTimeline({super.key, required this.dayStart, required this.segments, required this.cursor, required this.onSeek});

  /// Local midnight of the day shown, as a UTC instant.
  final DateTime dayStart;
  final List<Segment> segments;
  final DateTime? cursor;
  final ValueChanged<DateTime> onSeek;

  DateTime _at(double x, double w) {
    final f = (x / w).clamp(0.0, 1.0);
    return dayStart.add(Duration(seconds: (f * 86400).round()));
  }

  @override
  Widget build(BuildContext context) {
    final rtl = Directionality.of(context) == TextDirection.rtl;
    return LayoutBuilder(builder: (c, box) {
      final w = box.maxWidth;
      double toX(double x) => rtl ? w - x : x;
      return GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapUp: (d) => onSeek(_at(toX(d.localPosition.dx), w)),
        onHorizontalDragEnd: null,
        onHorizontalDragUpdate: (d) => onSeek(_at(toX(d.localPosition.dx), w)),
        child: CustomPaint(
          size: Size(w, 56),
          painter: _Painter(dayStart, segments, cursor, rtl),
        ),
      );
    });
  }
}

class _Painter extends CustomPainter {
  _Painter(this.day, this.segs, this.cursor, this.rtl);
  final DateTime day;
  final List<Segment> segs;
  final DateTime? cursor;
  final bool rtl;

  @override
  void paint(Canvas c, Size s) {
    double x(DateTime t) {
      final f = t.difference(day).inSeconds / 86400.0;
      final v = f.clamp(0.0, 1.0) * s.width;
      return rtl ? s.width - v : v;
    }

    const barTop = 18.0, barH = 18.0;
    c.drawRect(Rect.fromLTWH(0, barTop, s.width, barH), Paint()..color = Onz.panel);
    final rec = Paint()..color = Onz.online;
    for (final g in segs) {
      final a = x(g.start), b = x(g.end);
      c.drawRect(Rect.fromLTRB(a < b ? a : b, barTop, (a < b ? b : a).clamp(0, s.width) + .5, barTop + barH), rec);
    }
    final tick = Paint()
      ..color = Onz.border
      ..strokeWidth = 1;
    final tp = TextPainter(textDirection: TextDirection.ltr);
    for (var h = 0; h <= 24; h += 1) {
      final px = x(day.add(Duration(hours: h)));
      c.drawLine(Offset(px, barTop + barH), Offset(px, barTop + barH + (h % 6 == 0 ? 8 : 4)), tick);
      if (h % 6 == 0 && h < 24) {
        tp.text = TextSpan(text: h.toString().padLeft(2, '0'), style: const TextStyle(fontSize: 10, color: Onz.text2, fontFamily: 'Inter'));
        tp.layout();
        tp.paint(c, Offset((px - tp.width / 2).clamp(0, s.width - tp.width), barTop + barH + 9));
      }
    }
    if (cursor != null) {
      final px = x(cursor!);
      c.drawRect(Rect.fromLTWH(px - 1, 6, 2, barTop + barH - 2), Paint()..color = Onz.primary);
    }
  }

  @override
  bool shouldRepaint(_Painter o) => o.cursor != cursor || o.segs != segs || o.day != day || o.rtl != rtl;
}

/// The moment to play when the user picks [t]: inside a span as is, in a
/// gap the start of the next span, after the last span null.
DateTime? snapToRecording(List<Segment> segs, DateTime t) {
  for (final s in segs) {
    if (!t.isBefore(s.start) && t.isBefore(s.end)) return t;
    if (t.isBefore(s.start)) return s.start;
  }
  return null;
}
