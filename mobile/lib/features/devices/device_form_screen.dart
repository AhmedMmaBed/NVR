import 'dart:math';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import '../../app/theme.dart';
import '../../core/hik/isapi.dart';
import '../../core/hik/models.dart';
import '../../core/l10n.dart';
import '../../core/providers.dart';
import '../../widgets/common.dart';

/// Add / edit a recorder by IP, domain or VPN address. Saving first
/// connects and reads deviceInfo, so a device is never stored with an
/// address or password that does not work.
class DeviceFormScreen extends ConsumerStatefulWidget {
  const DeviceFormScreen({super.key, this.id});
  final String? id;
  @override
  ConsumerState<DeviceFormScreen> createState() => _DeviceFormState();
}

class _DeviceFormState extends ConsumerState<DeviceFormScreen> {
  final _form = GlobalKey<FormState>();
  final _name = TextEditingController();
  final _host = TextEditingController();
  final _http = TextEditingController(text: '80');
  final _rtsp = TextEditingController(text: '554');
  final _user = TextEditingController(text: 'admin');
  final _pw = TextEditingController();
  bool _https = false, _busy = false, _showPw = false;
  String _err = '';
  Device? _existing;

  @override
  void initState() {
    super.initState();
    if (widget.id != null) {
      _existing = deviceById(ref.read(devicesProvider), widget.id!);
      final d = _existing;
      if (d != null) {
        _name.text = d.name;
        _host.text = d.host;
        _http.text = '${d.httpPort}';
        _rtsp.text = '${d.rtspPort}';
        _user.text = d.username;
        _https = d.https;
      }
    }
  }

  @override
  void dispose() {
    for (final c in [_name, _host, _http, _rtsp, _user, _pw]) {
      c.dispose();
    }
    super.dispose();
  }

  static String _newId() {
    final r = Random.secure();
    return List.generate(12, (_) => r.nextInt(16).toRadixString(16)).join();
  }

  Future<void> _save() async {
    if (!_form.currentState!.validate()) return;
    setState(() {
      _busy = true;
      _err = '';
    });
    final store = ref.read(storeProvider);
    final ex = _existing;
    final pw = _pw.text.isEmpty && ex != null ? await store.password(ex.id) : _pw.text;
    final host = _host.text.trim();
    final sameEndpoint = ex != null && ex.host == host && ex.https == _https && ex.httpPort == int.parse(_http.text);
    final c = IsapiClient(
      host: host,
      port: int.parse(_http.text),
      https: _https,
      username: _user.text.trim(),
      password: pw,
      pinnedSha256: sameEndpoint ? ex.certSha256 : null,
    );
    try {
      final info = await c.deviceInfo();
      final d = Device(
        id: ex?.id ?? _newId(),
        name: _name.text.trim().isEmpty ? (info.name.isEmpty ? host : info.name) : _name.text.trim(),
        host: host,
        httpPort: int.parse(_http.text),
        rtspPort: int.parse(_rtsp.text),
        https: _https,
        username: _user.text.trim(),
        model: info.model,
        serial: info.serial,
        firmware: info.firmware,
        certSha256: _https ? (c.seenSha256 ?? (sameEndpoint ? ex.certSha256 : '')) : '',
      );
      await ref.read(devicesProvider.notifier).save(d, password: _pw.text.isEmpty && ex != null ? null : pw);
      if (mounted) context.go('/devices/${d.id}');
    } on HikError catch (e) {
      setState(() => _err = '${errText(context, e)} — ${e.message}');
    } finally {
      c.close();
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _delete() async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (c) => AlertDialog(
        backgroundColor: Onz.panel,
        content: Text(c.t('deleteQ')),
        actions: [
          TextButton(onPressed: () => Navigator.pop(c, false), child: Text(c.t('cancel'))),
          TextButton(onPressed: () => Navigator.pop(c, true), child: Text(c.t('delete'), style: const TextStyle(color: Onz.error))),
        ],
      ),
    );
    if (ok == true && _existing != null) {
      await ref.read(devicesProvider.notifier).delete(_existing!.id);
      if (mounted) context.go('/devices');
    }
  }

  @override
  Widget build(BuildContext context) {
    String? req(String? v) => (v ?? '').trim().isEmpty ? context.t('required') : null;
    String? port(String? v) {
      final n = int.tryParse(v ?? '');
      return n == null || n < 1 || n > 65535 ? '1–65535' : null;
    }

    final digits = [FilteringTextInputFormatter.digitsOnly];
    return Scaffold(
      appBar: AppBar(title: Text(context.t(_existing == null ? 'addDevice' : 'editDevice')), actions: [
        if (_existing != null) IconButton(tooltip: context.t('delete'), icon: const Icon(Icons.delete_outline), onPressed: _delete),
      ]),
      body: Form(
        key: _form,
        child: ListView(padding: const EdgeInsets.all(16), children: [
          TextFormField(controller: _name, decoration: InputDecoration(labelText: context.t('name'))),
          const SizedBox(height: 12),
          TextFormField(
            controller: _host,
            validator: req,
            keyboardType: TextInputType.url,
            autocorrect: false,
            decoration: InputDecoration(labelText: context.t('host'), hintText: '192.168.1.64 / nvr.example.com'),
          ),
          const SizedBox(height: 12),
          Row(children: [
            Expanded(child: TextFormField(controller: _http, validator: port, keyboardType: TextInputType.number, inputFormatters: digits, decoration: InputDecoration(labelText: context.t('httpPort')))),
            const SizedBox(width: 12),
            Expanded(child: TextFormField(controller: _rtsp, validator: port, keyboardType: TextInputType.number, inputFormatters: digits, decoration: InputDecoration(labelText: context.t('rtspPort')))),
          ]),
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(context.t('https')),
            value: _https,
            activeThumbColor: Onz.primary,
            onChanged: (v) => setState(() {
              _https = v;
              if (v && _http.text == '80') _http.text = '443';
              if (!v && _http.text == '443') _http.text = '80';
            }),
          ),
          TextFormField(controller: _user, validator: req, autocorrect: false, decoration: InputDecoration(labelText: context.t('user'))),
          const SizedBox(height: 12),
          TextFormField(
            controller: _pw,
            obscureText: !_showPw,
            autocorrect: false,
            enableSuggestions: false,
            validator: (v) => _existing == null ? req(v) : null,
            decoration: InputDecoration(
              labelText: context.t('password'),
              helperText: _existing == null ? null : context.t('pwKeep'),
              suffixIcon: IconButton(icon: Icon(_showPw ? Icons.visibility_off : Icons.visibility, size: 18), onPressed: () => setState(() => _showPw = !_showPw)),
            ),
          ),
          if (_err.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 12), child: Text(_err, style: const TextStyle(color: Onz.error, fontSize: 12))),
          const SizedBox(height: 20),
          FilledButton(
            onPressed: _busy ? null : _save,
            child: _busy
                ? Row(mainAxisSize: MainAxisSize.min, children: [
                    const SizedBox(width: 14, height: 14, child: CircularProgressIndicator(strokeWidth: 2, color: Colors.black)),
                    const SizedBox(width: 8),
                    Text(context.t('testing')),
                  ])
                : Text(context.t('testSave')),
          ),
        ]),
      ),
    );
  }
}
