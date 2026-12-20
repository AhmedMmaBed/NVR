import 'dart:io';

/// Same rule as the desktop SCM (internal/scm TypeForHost): private /
/// link-local addresses are LOCAL_LAN, other literal IPs DIRECT_IP, names
/// DOMAIN_DDNS. VPN cannot be told from the address alone on a phone, so
/// a VPN address shows as local or direct.
String classifyHost(String host) {
  final h = host.trim().replaceAll('[', '').replaceAll(']', '');
  final ip = InternetAddress.tryParse(h);
  if (ip == null) return h.toLowerCase().endsWith('.local') || !h.contains('.') ? 'LOCAL_LAN' : 'DOMAIN_DDNS';
  if (ip.isLoopback || ip.isLinkLocal) return 'LOCAL_LAN';
  if (ip.type == InternetAddressType.IPv4) {
    final b = ip.rawAddress;
    if (b[0] == 10 || (b[0] == 172 && b[1] >= 16 && b[1] <= 31) || (b[0] == 192 && b[1] == 168)) {
      return 'LOCAL_LAN';
    }
    return 'DIRECT_IP';
  }
  return (ip.rawAddress[0] & 0xfe) == 0xfc ? 'LOCAL_LAN' : 'DIRECT_IP';
}
