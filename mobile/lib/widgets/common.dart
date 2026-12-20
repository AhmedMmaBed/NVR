import 'package:material_ui/material_ui.dart';

import '../app/theme.dart';
import '../core/hik/models.dart';
import '../core/l10n.dart';

String errText(BuildContext c, HikError? e) => e == null ? '' : c.t('err.${e.kind.name}');

class SectionTitle extends StatelessWidget {
  const SectionTitle(this.text, {super.key, this.trailing});
  final String text;
  final Widget? trailing;
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsetsDirectional.fromSTEB(16, 20, 8, 8),
        child: Row(children: [
          Expanded(child: Text(text, style: const TextStyle(fontSize: 18, fontWeight: FontWeight.w600))),
          ?trailing,
        ]),
      );
}

class StatusDot extends StatelessWidget {
  const StatusDot(this.ok, {super.key, this.size = 8});
  final bool? ok;
  final double size;
  @override
  Widget build(BuildContext context) => Container(
        width: size,
        height: size,
        decoration: BoxDecoration(
            shape: BoxShape.circle, color: ok == null ? Onz.warn : (ok! ? Onz.online : Onz.error)),
      );
}

class Banner2 extends StatelessWidget {
  const Banner2(this.text, {super.key, this.color = Onz.warn, this.icon = Icons.info_outline});
  final String text;
  final Color color;
  final IconData icon;
  @override
  Widget build(BuildContext context) => Container(
        margin: const EdgeInsets.fromLTRB(12, 8, 12, 0),
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
        decoration: BoxDecoration(
          color: color.withValues(alpha: .10),
          border: Border.all(color: color.withValues(alpha: .5)),
          borderRadius: BorderRadius.circular(4),
        ),
        child: Row(children: [
          Icon(icon, size: 16, color: color),
          const SizedBox(width: 8),
          Expanded(child: Text(text, style: const TextStyle(fontSize: 12))),
        ]),
      );
}
