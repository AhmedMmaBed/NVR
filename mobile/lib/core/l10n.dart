import 'package:material_ui/material_ui.dart';

/// Small key → text table for Arabic and English. Arabic switches the
/// whole app to RTL through Flutter's own localization delegates.
class L {
  L(this.locale);
  final Locale locale;
  bool get ar => locale.languageCode == 'ar';

  static L of(BuildContext c) => L(Localizations.localeOf(c));

  String t(String k) => (ar ? _ar[k] : _en[k]) ?? _en[k] ?? k;

  static const _en = <String, String>{
    'app': 'Onz View',
    'home': 'Home', 'devices': 'Devices', 'live': 'Live', 'playback': 'Playback', 'settings': 'Settings',
    'totalCams': 'Cameras', 'online': 'Online', 'offline': 'Offline', 'nvrs': 'Recorders',
    'favorites': 'Favourites', 'noFav': 'Star cameras in a device to pin them here.',
    'addDevice': 'Add device', 'editDevice': 'Edit device', 'noDevices': 'No devices yet. Add a recorder by its IP address or domain.',
    'name': 'Name', 'host': 'IP address or domain', 'httpPort': 'HTTP port', 'rtspPort': 'RTSP port', 'https': 'HTTPS',
    'user': 'Username', 'password': 'Password', 'pwKeep': 'Leave empty to keep the saved password',
    'testSave': 'Test & save', 'testing': 'Connecting…', 'delete': 'Delete', 'deleteQ': 'Delete this device from the app?',
    'cancel': 'Cancel', 'refresh': 'Refresh', 'search': 'Search cameras', 'cameras': 'cameras',
    'fromCache': 'Showing the last saved list', 'liveAll': 'Live view', 'addToView': 'Add camera',
    'layout': 'Layout', 'empty': 'Empty', 'loading': 'Connecting', 'reconnecting': 'Reconnecting', 'noSignal': 'No signal',
    'mute': 'Sound off', 'unmute': 'Sound on', 'snapshot': 'Snapshot', 'saved': 'Saved to', 'fullscreen': 'Full screen',
    'ptzNo': 'PTZ is not available in this version', 'date': 'Date', 'pickCam': 'Choose a camera',
    'noRec': 'No recordings on this day', 'searching': 'Searching recordings…', 'speedNo': 'Playback speed is not available in this version',
    'language': 'Language', 'system': 'Phone language', 'wifiQ': 'Quality on Wi-Fi', 'cellQ': 'Quality on mobile data',
    'q.auto': 'Automatic', 'q.sub': 'Low (sub stream)', 'q.main': 'High (main stream)', 'maxStreams': 'Max cameras at once',
    'hw': 'Hardware decoding', 'about': 'About', 'privacy': 'Privacy',
    'privacyText': 'Onz View talks directly to your recorders. Passwords stay in the phone\'s secure storage and are never sent anywhere else. No video is recorded or uploaded.',
    'localMode': 'Local mode: direct connection to your recorders, no Onz account needed.',
    'conn': 'Connection', 'cert': 'Certificate', 'model': 'Model', 'serial': 'Serial', 'firmware': 'Firmware',
    'err.offline': 'Cannot reach the device', 'err.auth': 'Wrong username or password', 'err.permission': 'This user has no permission',
    'err.notSupported': 'Not supported by this device', 'err.other': 'Device error', 'required': 'Required',
    't.LOCAL_LAN': 'Local network', 't.DIRECT_IP': 'Direct IP', 't.DOMAIN_DDNS': 'Domain', 'tooMany': 'Limited to',
    'recent': 'Recent cameras', 'today': 'Today',
  };

  static const _ar = <String, String>{
    'app': 'Onz View',
    'home': 'الرئيسية', 'devices': 'الأجهزة', 'live': 'مباشر', 'playback': 'المراجعة', 'settings': 'الإعدادات',
    'totalCams': 'الكاميرات', 'online': 'متصلة', 'offline': 'غير متصلة', 'nvrs': 'أجهزة التسجيل',
    'favorites': 'المفضلة', 'noFav': 'علّم الكاميرات بنجمة من صفحة الجهاز عشان تظهر هنا.',
    'addDevice': 'إضافة جهاز', 'editDevice': 'تعديل الجهاز', 'noDevices': 'لا توجد أجهزة. أضف جهاز تسجيل بعنوان IP أو دومين.',
    'name': 'الاسم', 'host': 'عنوان IP أو دومين', 'httpPort': 'منفذ HTTP', 'rtspPort': 'منفذ RTSP', 'https': 'HTTPS',
    'user': 'اسم المستخدم', 'password': 'كلمة المرور', 'pwKeep': 'اتركها فاضية عشان تفضل كلمة المرور المحفوظة',
    'testSave': 'اختبار وحفظ', 'testing': 'جاري الاتصال…', 'delete': 'حذف', 'deleteQ': 'حذف الجهاز ده من التطبيق؟',
    'cancel': 'إلغاء', 'refresh': 'تحديث', 'search': 'بحث في الكاميرات', 'cameras': 'كاميرا',
    'fromCache': 'دي آخر قائمة محفوظة', 'liveAll': 'عرض مباشر', 'addToView': 'إضافة كاميرا',
    'layout': 'التقسيم', 'empty': 'فارغ', 'loading': 'جاري الاتصال', 'reconnecting': 'إعادة الاتصال', 'noSignal': 'لا توجد إشارة',
    'mute': 'كتم الصوت', 'unmute': 'تشغيل الصوت', 'snapshot': 'لقطة', 'saved': 'اتحفظت في', 'fullscreen': 'ملء الشاشة',
    'ptzNo': 'التحكم PTZ غير متاح في الإصدار ده', 'date': 'التاريخ', 'pickCam': 'اختار كاميرا',
    'noRec': 'لا توجد تسجيلات في اليوم ده', 'searching': 'جاري البحث في التسجيلات…', 'speedNo': 'سرعة التشغيل غير متاحة في الإصدار ده',
    'language': 'اللغة', 'system': 'لغة الموبايل', 'wifiQ': 'الجودة على Wi-Fi', 'cellQ': 'الجودة على بيانات الموبايل',
    'q.auto': 'تلقائي', 'q.sub': 'منخفضة (البث الفرعي)', 'q.main': 'عالية (البث الرئيسي)', 'maxStreams': 'أقصى عدد كاميرات مع بعض',
    'hw': 'فك الترميز بالهاردوير', 'about': 'عن التطبيق', 'privacy': 'الخصوصية',
    'privacyText': 'Onz View بيتصل بأجهزة التسجيل بتاعتك مباشرة. كلمات المرور محفوظة في التخزين الآمن للموبايل ومش بتتبعت لأي مكان تاني. مفيش أي فيديو بيتسجل أو يترفع.',
    'localMode': 'الوضع المحلي: اتصال مباشر بأجهزتك من غير حساب Onz.',
    'conn': 'الاتصال', 'cert': 'الشهادة', 'model': 'الموديل', 'serial': 'السيريال', 'firmware': 'السوفت وير',
    'err.offline': 'مش قادر يوصل للجهاز', 'err.auth': 'اسم المستخدم أو كلمة المرور غلط', 'err.permission': 'المستخدم ده معندوش صلاحية',
    'err.notSupported': 'الجهاز مش بيدعم ده', 'err.other': 'خطأ من الجهاز', 'required': 'مطلوب',
    't.LOCAL_LAN': 'شبكة محلية', 't.DIRECT_IP': 'IP مباشر', 't.DOMAIN_DDNS': 'دومين', 'tooMany': 'الحد الأقصى',
    'recent': 'آخر الكاميرات', 'today': 'النهارده',
  };
}

extension LX on BuildContext {
  String t(String k) => L.of(this).t(k);
}
