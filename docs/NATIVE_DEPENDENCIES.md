# الاعتماديات الأصلية

| المكوّن | الملف | المعمارية | المصدر | إلزامي؟ |
|---|---|---|---|---|
| محرك الفيديو | `libmpv-2.dll` | Windows x64 | بناءات mpv الرسمية المشار إليها في https://mpv.io/installation/ (مثل حزمة `mpv-dev-x86_64-*` من shinchiro) | للعرض فقط. بدونها تعمل الإدارة |
| Vulkan loader | `vulkan-1.dll` | Windows x64 (System32) | يأتي مع تعريف كرت الشاشة؛ على ويندوز سيرفر/بدون GPU: LunarG Vulkan Runtime من https://vulkan.lunarg.com/sdk/home | نعم لتحميل libmpv (ثبت ميدانيًا: بدونه يفشل التحميل بخطأ 126) |
| واجهة المستخدم | Microsoft Edge WebView2 Runtime | x64 | https://developer.microsoft.com/microsoft-edge/webview2/ (Evergreen). مثبّت مسبقًا في Windows 10/11، غير موجود عادة في Windows Server — يثبّته setup.ps1 | لا: بدونه يعمل التطبيق بالواجهة القديمة |
| Credential Manager | `advapi32.dll` | نظام | ويندوز | نعم (موجود دائمًا) |
| Common Controls v6 | `comctl32.dll` | نظام | ويندوز (عبر الـManifest) | نعم |
| GPU decode | D3D11 / DXVA2 | نظام + تعريف كرت الشاشة | ويندوز | لا (يرجع لفك برمجي) |

- لا يوجد cgo. البناء يحتاج Go فقط.
- الترخيص: بناءات libmpv إما LGPL أو GPL حسب خيارات البناء. راجع ترخيص الحزمة التي توزّعها قبل التوزيع الداخلي/الخارجي.
- ضع الـDLL بجوار `OnzView.exe`. لا يُبحث عنه في مسارات أخرى عمدًا (تجنّب DLL hijacking من مسار PATH غير متحكم به يبقى مسؤولية التثبيت: ثبّت في `Program Files`).
- Hikvision Device Network SDK **غير مستخدم** في هذه النسخة.

## Fonts embedded in the UI

`internal/webui/index.html` embeds two web fonts as base64 WOFF2, so the UI looks the same on PCs without internet access:

- **Inter** (Latin subset, variable weight 400–700): SIL Open Font License 1.1, https://github.com/rsms/inter
- **IBM Plex Sans Arabic** (Arabic subset, weights 400/500/600/700): SIL Open Font License 1.1, https://github.com/IBM/plex

Both files come from Google Fonts. The OFL allows embedding and redistribution with software; the fonts must not be sold on their own.

The mobile app (`mobile/assets/fonts`) bundles the same two families as full TTF files (Inter 400–700, IBM Plex Sans Arabic 400–700), same licence. Its video player is media_kit, which ships libmpv/FFmpeg builds per platform: the same licence review as the desktop applies (PRODUCT_PLAN.md).
