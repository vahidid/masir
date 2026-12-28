const fa = {
  app: 'مسیر',
  overview: 'نمای کلی', exits: 'خروجی‌ها', rules: 'قانون‌ها', traffic: 'ترافیک زنده', settings: 'تنظیمات',
  on: 'روشن', off: 'خاموش', isOn: 'مسیر روشن است', isOff: 'مسیر خاموش است', starting: 'در حال روشن شدن…', stopping: 'در حال خاموش شدن…', readyCount: (n: string, all: string) => `${n} از ${all} خروجی متصل شد`,
  toggle: 'روشن یا خاموش کردن مسیر',
  summary: (exits: string, rules: string) => `${exits} خروجی متصل · ${rules} قانون فعال`,
  connectedCount: (n: string) => `${n} خروجی متصل`,
  down: 'دانلود', up: 'آپلود', today: 'امروز', usedToday: 'مصرف امروز', speed: 'سرعت', total: 'مجموع',
  liveSpeed: 'سرعت لحظه‌ای', flow: 'مسیر برنامه‌ها', otherApps: 'بقیهٔ برنامه‌ها', thisMac: 'این مک', moreExits: (n: string) => `${n} خروجی دیگر`, unknownApp: 'برنامهٔ نامشخص', noTraffic: 'هنوز ترافیکی رد نشده است.',
  direct: 'اینترنت مستقیم', block: 'مسدود', isDefault: 'پیش‌فرض',
  addExit: 'افزودن خروجی', editExit: 'ویرایش خروجی', firstExit: 'افزودن اولین خروجی',
  emptyExits: 'اولین خروجی را اضافه کن', emptyExitsText: 'VPN، DNS یا کارت شبکه‌ای که داری اینجا اضافه می‌شود تا برنامه‌ها از آن رد شوند.',
  addRule: 'افزودن قانون', editRule: 'ویرایش قانون', deleteRule: 'حذف قانون', saveRule: 'ذخیرهٔ قانون',
  emptyRules: 'هنوز قانونی نداری', emptyRulesText: 'برنامه یا سایت را انتخاب کن و بگو از کدام خروجی برود.',
  rulesHint: 'از بالا به پایین؛ اولین قانونی که جور دربیاید اجرا می‌شود.',
  everythingElse: 'بقیهٔ ترافیک', defaultExit: 'خروجی پیش‌فرض',
  move: 'جابه‌جایی قانون با کلیدهای بالا و پایین',
  connect: 'اتصال', disconnect: 'قطع اتصال', retry: 'تلاش دوباره', enterCode: 'وارد کردن کد', signIn: 'ورود',
  test: 'تست سرعت پاسخ', milliseconds: (n: string) => `${n} میلی‌ثانیه`,
  edit: 'ویرایش', remove: 'حذف', save: 'ذخیره', cancel: 'انصراف', close: 'بستن', add: 'افزودن',
  statusOff: 'خاموش', statusConnecting: 'در حال اتصال…', statusAuth: 'منتظر ورود', statusConnected: 'متصل', statusError: 'خطا',
  removeExitTitle: (name: string) => `«${name}» حذف شود؟`, removeExitText: 'مشخصات و رمز این خروجی هم پاک می‌شود.',
  kindDirect: 'DNS دلخواه', kindInterface: 'کارت شبکه', kindV2ray: 'V2Ray / Xray', kindOpenvpn: 'OpenVPN', kindFortinet: 'FortiGate', kindOpenconnect: 'OpenConnect', kindWireguard: 'WireGuard', kindNetbird: 'NetBird',
  name: 'نام', color: 'رنگ', colorN: (n: string) => `رنگ ${n}`, optional: '(اختیاری)',
  link: 'لینک اتصال', links: (n: string) => `${n} سرور پیدا شد`,
  dns: 'نشانی DNS', dnsOptional: 'DNS این خروجی', card: 'کارت شبکه', noCards: 'کارت شبکهٔ دیگری وصل نیست.',
  pickFile: (type: string) => `انتخاب فایل ‎${type}`, dropFile: 'یا فایل را اینجا رها کن', pasteConfig: 'یا متن کانفیگ را بچسبان', changeFile: 'انتخاب فایل دیگر', fileSaved: 'فایل ذخیره شده است',
  netbirdServer: 'نشانی سرور NetBird', setupKey: 'کلید نصب (Setup key)', setupKeyHint: 'بدون این کلید، با حساب شرکت در مرورگر وارد می‌شوی.',
  server: 'نشانی سرور', username: 'نام کاربری', password: 'رمز عبور', passwordSaved: 'ذخیره شده', protocol: 'نوع سرور',
  more: 'تنظیمات بیشتر', realm: 'Realm', group: 'گروه', totp: 'کلید کد یک‌بارمصرف', totpHint: 'با این کلید، کد خودکار وارد می‌شود.',
  autoInternal: 'شبکهٔ داخلی شرکت خودکار از این VPN برود',
  asksCode: 'با کد وصل می‌شود', oneTimeCode: 'کد یک‌بارمصرف', confirm: 'تأیید و اتصال',
  browserWaiting: 'صفحهٔ ورود باز شد', browserText: 'بعد از ورود، اتصال خودکار برقرار می‌شود.', openPage: 'باز کردن صفحهٔ ورود',
  apps: 'برنامه‌ها', searchApps: 'جست‌وجوی برنامه…', otherApp: 'برنامه یا فایل اجرایی دیگر…', sites: 'سایت‌ها یا IP', removeItem: (x: string) => `حذف ${x}`,
  match: 'شرط قانون', matchEither: 'این برنامه‌ها و این سایت‌ها', matchBoth: 'این سایت‌ها فقط در این برنامه‌ها', onlyOn: 'فقط سایت‌های', via: 'از این خروجی برود',
  search: 'جست‌وجوی برنامه یا سایت…', all: 'همه', pause: 'توقف', resume: 'ادامه', connections: (n: string) => `${n} اتصال`,
  site: 'سایت', rule: 'قانون', exit: 'خروجی', internal: 'شبکهٔ داخلی', noMatch: 'چیزی پیدا نشد.', trafficOff: 'برای دیدن ترافیک، مسیر را روشن کن.',
  readyLists: 'بسته‌های آماده', readyListsText: 'هر بسته یک قانون می‌شود و نشانی‌هایش خودکار به‌روز می‌مانند.', fromLists: 'انتخاب از بسته‌های آماده…',
  startTitle: 'با بسته‌های آماده شروع کن', startText: 'سرویس‌های تحریمی و فیلترشده را یک‌جا انتخاب کن و بگو از کدام خروجی بروند.', seeLists: 'دیدن بسته‌ها',
  listsOf: (day: string) => `فهرست ${day}`, listsAuto: 'هر روز خودکار بررسی می‌شود.', checkLists: 'بررسی به‌روزرسانی', checking: 'در حال بررسی…', upToDate: 'به‌روز است', adding: 'در حال افزودن…', inRules: 'در قانون‌ها هست',
  packs: {
    sanctioned: { name: 'تحریمی‌ها', short: 'تحریمی', text: 'خودشان ایران را راه نمی‌دهند. DNS رفع تحریم یا VPN لازم دارند.' },
    filtered: { name: 'فیلترشده‌ها', short: 'فیلترشده', text: 'در ایران بسته‌اند و بیشترشان VPN لازم دارند.' },
    other: { name: 'بسته‌های دیگر', short: '', text: '' },
  },
  packRule: (group: string, name: string) => `${group}: ${name}`, addRules: (n: string) => `افزودن ${n} قانون`, rulesAdded: (n: string) => `${n} قانون اضافه شد.`,
  needExit: 'برای این بسته‌ها یک DNS یا VPN انتخاب کن.', siteCount: (n: string) => `${n} نشانی`, sitesOf: (n: string, name: string) => `${name}: ${n} نشانی`, chooseAll: 'انتخاب همه', chooseNone: 'برداشتن همه',
  groupNet: 'اینترنت و DNS', groupVpn: 'VPN', groupV2ray: 'V2Ray', searchExits: 'جست‌وجوی خروجی…',
  exitFilter: { all: 'همه', on: 'روشن', net: 'اینترنت و DNS', vpn: 'VPN', v2ray: 'V2Ray' },
  ruleCount: (n: string) => `${n} قانون`, serverGone: 'دیگر در اشتراک نیست', noAnswer: 'پاسخ نداد', testAll: 'تست همه', testingAll: 'در حال تست…', showAll: (n: string) => `نمایش هر ${n} سرور`, showFew: 'نمایش کمتر',
  subscription: 'اشتراک', oneServer: 'یک سرور', subLink: 'نشانی اشتراک', newSubLink: 'نشانی جدید اشتراک', addSub: 'افزودن اشتراک', editSub: 'ویرایش اشتراک', removeSub: 'حذف اشتراک', updateSub: 'به‌روزرسانی',
  removeSubText: (n: string) => `${n} سرور این اشتراک هم حذف می‌شود.`, updatedAt: (when: string) => `به‌روزرسانی: ${when}`, subFailed: (why: string) => `به‌روزرسانی نشد. ${why}`,
  usedOf: (used: string, total: string) => `${used} از ${total}`, usedSize: (used: string) => `مصرف ${used}`, until: (day: string) => `تا ${day}`, ended: (day: string) => `${day} تمام شد`,
  subReady: (name: string, n: string) => `«\u2068${name}\u2069» با ${n} سرور اضافه شد. سرور دلخواهت را روشن کن.`, subUpdated: (n: string) => `اشتراک به‌روز شد: ${n} سرور.`, subAdded: (n: string) => `${n} سرور تازه است.`,
  addToRule: 'افزودن به قانون', newRule: 'قانون جدید…', newRuleIn: (app: string) => `قانون جدید، فقط در \u2068${app}\u2069…`, newRuleVia: 'قانون جدید با این خروجی…',
  editRuleOf: (name: string) => `ویرایش قانون «\u2068${name}\u2069»…`, wholeSite: (x: string) => `کل \u2068${x}\u2069`, onlySite: (x: string) => `فقط \u2068${x}\u2069`,
  copyAddress: 'کپی نشانی', copied: 'نشانی کپی شد.', seeTraffic: 'دیدن ترافیک', inFinder: 'نمایش در Finder', makeDefault: 'خروجی پیش‌فرض شود',
  turnOn: 'روشن کردن', turnOff: 'خاموش کردن', toTop: 'بردن به بالای فهرست', actionsOf: (x: string) => `کارهای \u2068${x}\u2069`, undo: 'برگرداندن',
  nowVia: (x: string, exit: string) => `\u2068${x}\u2069 از «\u2068${exit}\u2069» می‌رود.`, nowBlocked: (x: string) => `\u2068${x}\u2069 مسدود شد.`,
  nowInRule: (x: string, rule: string) => `\u2068${x}\u2069 به قانون «\u2068${rule}\u2069» اضافه شد.`, ruleLifted: 'این قانون بالاتر رفت تا اجرا شود.',
  ruleDeleted: (x: string) => `قانون «\u2068${x}\u2069» حذف شد.`, testing: (x: string) => `تست \u2068${x}\u2069…`, answered: (x: string, time: string) => `\u2068${x}\u2069 در ${time} پاسخ داد.`,
  look: 'ظاهر و زبان', language: 'زبان', theme: 'پوسته', system: 'سیستم', light: 'روشن', dark: 'تیره',
  startup: 'شروع', loginItem: 'اجرا هنگام ورود به macOS',
  service: 'سرویس پس‌زمینه', serviceOK: 'نصب شده و فعال', removeService: 'حذف سرویس',
  version: 'نسخهٔ مسیر', thisVersion: (v: string) => `نسخهٔ \u2068${v}\u2069`, newVersion: (v: string) => `نسخهٔ \u2068${v}\u2069 آماده است`, aNewVersion: 'نسخهٔ جدید', lastCheck: (when: string) => `آخرین بررسی: ${when}`,
  checkVersion: 'بررسی نسخهٔ جدید', updateApp: 'به‌روزرسانی', updateSteps: 'بعد از دانلود، مسیر بسته و باز می‌شود و سرویس هم به‌روز می‌شود.', downloading: (part: string) => `در حال دانلود… ${part}`, restarting: 'در حال باز شدن دوباره…',
  removeServiceTitle: 'سرویس حذف شود؟', removeServiceText: 'همهٔ خروجی‌ها قطع می‌شوند. خروجی‌ها و قانون‌ها می‌مانند.',
  welcome: 'به مسیر خوش آمدی', welcomeText: 'برای هدایت ترافیک برنامه‌ها، مسیر یک سرویس پس‌زمینه نصب می‌کند. macOS یک بار رمز مدیر را می‌پرسد.',
  install: 'نصب سرویس', installing: 'در حال نصب…', updateService: 'به‌روزرسانی سرویس', updateText: 'نسخهٔ جدید مسیر به سرویس جدید نیاز دارد. macOS رمز مدیر را می‌پرسد.',
  stopped: 'سرویس پاسخ نمی‌دهد', stoppedText: 'با نصب دوباره درست می‌شود. خروجی‌ها و قانون‌ها می‌مانند.', reinstall: 'نصب دوباره',
  openApp: 'باز کردن مسیر', quit: 'خروج',
  checkCert: 'بررسی گواهی', certTitle: 'گواهی سرور تأیید نشد', certText: 'اگر این سرور مال شرکت توست و اثر انگشت آن درست است، می‌توانی به آن اعتماد کنی.',
  certOwner: 'صاحب گواهی', certExpires: 'اعتبار تا', certFingerprint: 'اثر انگشت SHA-256', trust: 'اعتماد به این سرور', details: 'جزئیات',
  loading: 'در حال بارگذاری…',
  errors: {
    name_required: 'نام را بنویس.', interface_required: 'یک کارت شبکه انتخاب کن.', link_required: 'لینک را وارد کن.', file_required: 'فایل ‎.ovpn را انتخاب کن.', wg_required: 'فایل ‎.conf را انتخاب کن یا متنش را بچسبان.', wg_invalid: 'این کانفیگ WireGuard درست نیست.', wg_amnezia: 'این کانفیگ برای AmneziaWG است و پشتیبانی نمی‌شود.',
    server_required: 'نشانی سرور را بنویس.', server_invalid: 'نشانی سرور درست نیست.', dns_invalid: 'یک IP یا نشانی https وارد کن.',
    link_invalid: 'این لینک شناخته نشد.', link_network: 'نوع انتقال این لینک پشتیبانی نمی‌شود.', link_unsafe: 'این کانفیگ گزینه‌ای دارد که اجازه ندارد.',
    download: 'فهرست سرورها دانلود نشد.', ovpn_invalid: 'این فایل ‎.ovpn درست نیست.', ovpn_no_server: 'در این فایل نشانی سرور نیست.', ovpn_tap: 'حالت TAP پشتیبانی نمی‌شود.',
    ovpn_file_missing: 'این فایل به فایل دیگری نیاز دارد. با دکمهٔ «انتخاب فایل» و از کنار همان فایل‌ها انتخابش کن.', ovpn_pkcs12: 'فایل PKCS#12 پشتیبانی نمی‌شود.',
    sub_url: 'نشانی اشتراک باید با https:// شروع شود.', sub_empty: 'در این نشانی سروری پیدا نشد.', sub_refused: 'سرویس‌دهنده این اشتراک را نپذیرفت. لینک و تاریخ پایانش را بررسی کن.', sub_devices: 'سهم دستگاه‌های این اشتراک پر شده است. یکی از دستگاه‌ها را در سرویس‌دهنده حذف کن.', sub_exists: 'این اشتراک را قبلاً اضافه کرده‌ای.', sub_used: 'یک قانون از سرورهای این اشتراک استفاده می‌کند. اول آن قانون را عوض کن.', sub_missing: 'این اشتراک دیگر وجود ندارد.',
    lists_download: 'فهرست تازه دانلود نشد. کمی بعد دوباره امتحان کن.', site_invalid: 'این سایت یا IP درست نیست.', rule_empty: 'دست‌کم یک برنامه یا سایت انتخاب کن.', exit_missing: 'یک خروجی انتخاب کن.',
    exit_used: 'یک قانون از این خروجی استفاده می‌کند. اول آن قانون را عوض کن.', exit_default: 'این خروجی پیش‌فرض است. اول پیش‌فرض را عوض کن.', exit_off: 'این خروجی خاموش است.',
    signin_port: 'یک برنامهٔ VPN دیگر، مثل FortiClient، پورت ورود را گرفته است. آن را ببند.', signin_closed: 'ورود کامل نشد.', url_invalid: 'صفحهٔ ورود امن نیست.',
    install_failed: 'نصب انجام نشد.', update_check: 'نسخهٔ جدید بررسی نشد. اتصال به گیت‌هاب را بررسی کن.', update_download: 'نسخهٔ جدید دانلود نشد. دوباره امتحان کن.', update_place: 'مسیر از این پوشه به‌روز نمی‌شود. آن را به پوشهٔ Applications ببر و دوباره باز کن.', update_install: 'نسخهٔ جدید نصب نشد. مسیر همان نسخهٔ قبلی است.', service_blocked: 'macOS جلوی اجرای سرویس را گرفت.', login_item: 'macOS این تغییر را نپذیرفت.', engine: 'مسیر روشن نشد.', unknown: 'انجام نشد.', service: 'سرویس پاسخ نداد.',
  } as Record<string, string>,
  live: {
    cert: 'گواهی سرور تأیید نشد.', time: 'سرور پاسخ نداد.', auth: 'نام کاربری، رمز یا کد پذیرفته نشد.', name: 'نشانی سرور پیدا نشد.', refused: 'سرور اتصال را نپذیرفت.',
    other: 'اتصال برقرار نشد.', off: 'خروجی این قانون خاموش است.', network: 'اینترنت در دسترس نیست.', signin: 'ورود کامل نشد. دوباره تلاش کن.',
  },
  bits: ['بیت', 'کیلوبیت', 'مگابیت', 'گیگابیت'], bytes: ['بایت', 'کیلوبایت', 'مگابایت', 'گیگابایت', 'ترابایت'],
}

type Strings = typeof fa

const en: Strings = {
  app: 'Masir',
  overview: 'Overview', exits: 'Exits', rules: 'Rules', traffic: 'Live traffic', settings: 'Settings',
  on: 'On', off: 'Off', isOn: 'Masir is on', isOff: 'Masir is off', starting: 'Starting…', stopping: 'Turning off…', readyCount: (n, all) => `${n} of ${all} exits connected`,
  toggle: 'Turn Masir on or off',
  summary: (exits, rules) => `${exits} connected · ${rules} active rules`,
  connectedCount: (n) => `${n} connected`,
  down: 'Download', up: 'Upload', today: 'Today', usedToday: 'Used today', speed: 'Speed', total: 'Total',
  liveSpeed: 'Speed now', flow: 'Where apps go', otherApps: 'Other apps', thisMac: 'This Mac', moreExits: (n) => `${n} more exits`, unknownApp: 'Unknown app', noTraffic: 'No traffic yet.',
  direct: 'Direct internet', block: 'Blocked', isDefault: 'Default',
  addExit: 'Add exit', editExit: 'Edit exit', firstExit: 'Add your first exit',
  emptyExits: 'Add your first exit', emptyExitsText: 'Add a VPN, a DNS or a network card, then send apps through it.',
  addRule: 'Add rule', editRule: 'Edit rule', deleteRule: 'Delete rule', saveRule: 'Save rule',
  emptyRules: 'No rules yet', emptyRulesText: 'Choose an app or a site, then choose its exit.',
  rulesHint: 'Top to bottom. The first rule that fits is used.',
  everythingElse: 'Everything else', defaultExit: 'Default exit',
  move: 'Move the rule with the up and down keys',
  connect: 'Connect', disconnect: 'Disconnect', retry: 'Try again', enterCode: 'Enter code', signIn: 'Sign in',
  test: 'Test response time', milliseconds: (n) => `${n} ms`,
  edit: 'Edit', remove: 'Delete', save: 'Save', cancel: 'Cancel', close: 'Close', add: 'Add',
  statusOff: 'Off', statusConnecting: 'Connecting…', statusAuth: 'Sign-in needed', statusConnected: 'Connected', statusError: 'Error',
  removeExitTitle: (name) => `Delete “${name}”?`, removeExitText: 'Its settings and password are deleted too.',
  kindDirect: 'Custom DNS', kindInterface: 'Network card', kindV2ray: 'V2Ray / Xray', kindOpenvpn: 'OpenVPN', kindFortinet: 'FortiGate', kindOpenconnect: 'OpenConnect', kindWireguard: 'WireGuard', kindNetbird: 'NetBird',
  name: 'Name', color: 'Colour', colorN: (n) => `Colour ${n}`, optional: '(optional)',
  link: 'Share link', links: (n) => `${n} servers found`,
  dns: 'DNS address', dnsOptional: 'DNS for this exit', card: 'Network card', noCards: 'No other network card is connected.',
  pickFile: (type) => `Choose ${type} file`, dropFile: 'or drop the file here', pasteConfig: 'Or paste the config text', changeFile: 'Choose another file', fileSaved: 'File is saved',
  netbirdServer: 'NetBird server address', setupKey: 'Setup key', setupKeyHint: 'Without this key, you sign in with your company account in the browser.',
  server: 'Server address', username: 'User name', password: 'Password', passwordSaved: 'Saved', protocol: 'Server type',
  more: 'More settings', realm: 'Realm', group: 'Group', totp: 'One-time code key', totpHint: 'With this key, the code is filled in for you.',
  autoInternal: 'Send the company network through this VPN automatically',
  asksCode: 'Needs a code to connect', oneTimeCode: 'One-time code', confirm: 'Confirm and connect',
  browserWaiting: 'The sign-in page is open', browserText: 'The connection starts when you finish.', openPage: 'Open the sign-in page',
  apps: 'Apps', searchApps: 'Search apps…', otherApp: 'Another app or program…', sites: 'Sites or IP addresses', removeItem: (x) => `Remove ${x}`,
  match: 'Rule condition', matchEither: 'These apps and these sites', matchBoth: 'These sites only in these apps', onlyOn: 'only on', via: 'Send through',
  search: 'Search apps or sites…', all: 'All', pause: 'Pause', resume: 'Resume', connections: (n) => `${n} connections`,
  site: 'Site', rule: 'Rule', exit: 'Exit', internal: 'Company network', noMatch: 'Nothing found.', trafficOff: 'Turn Masir on to see traffic.',
  readyLists: 'Ready lists', readyListsText: 'Each list becomes a rule, and its addresses stay up to date.', fromLists: 'Choose from ready lists…',
  startTitle: 'Start with ready lists', startText: 'Choose sanctioned and filtered services together, then choose their exit.', seeLists: 'See the lists',
  listsOf: (day) => `List of ${day}`, listsAuto: 'Checked every day.', checkLists: 'Check for updates', checking: 'Checking…', upToDate: 'Up to date', adding: 'Adding…', inRules: 'Already in your rules',
  packs: {
    sanctioned: { name: 'Sanctioned', short: 'Sanctioned', text: 'These services refuse Iran. They need an unblocking DNS or a VPN.' },
    filtered: { name: 'Filtered', short: 'Filtered', text: 'Blocked inside Iran. Most of them need a VPN.' },
    other: { name: 'Other lists', short: '', text: '' },
  },
  packRule: (group, name) => `${group}: ${name}`, addRules: (n) => (n === '1' ? 'Add 1 rule' : `Add ${n} rules`), rulesAdded: (n) => (n === '1' ? '1 rule added.' : `${n} rules added.`),
  needExit: 'Choose a DNS or a VPN for these lists.', siteCount: (n) => `${n} addresses`, sitesOf: (n, name) => `${name}: ${n} addresses`, chooseAll: 'Select all', chooseNone: 'Clear all',
  groupNet: 'Internet and DNS', groupVpn: 'VPN', groupV2ray: 'V2Ray', searchExits: 'Search exits…',
  exitFilter: { all: 'All', on: 'On', net: 'Internet and DNS', vpn: 'VPN', v2ray: 'V2Ray' },
  ruleCount: (n) => (n === '1' ? '1 rule' : `${n} rules`), serverGone: 'No longer in the subscription', noAnswer: 'No answer', testAll: 'Test all', testingAll: 'Testing…', showAll: (n) => `Show all ${n} servers`, showFew: 'Show fewer',
  subscription: 'Subscription', oneServer: 'One server', subLink: 'Subscription address', newSubLink: 'New subscription address', addSub: 'Add subscription', editSub: 'Edit subscription', removeSub: 'Delete subscription', updateSub: 'Update',
  removeSubText: (n) => (n === '1' ? 'Its server is deleted too.' : `Its ${n} servers are deleted too.`), updatedAt: (when) => `Updated ${when}`, subFailed: (why) => `Not updated. ${why}`,
  usedOf: (used, total) => `${used} of ${total}`, usedSize: (used) => `${used} used`, until: (day) => `Until ${day}`, ended: (day) => `Ended ${day}`,
  subReady: (name, n) => `“${name}” was added with ${n === '1' ? '1 server' : `${n} servers`}. Turn on the one you want.`, subUpdated: (n) => `Subscription updated: ${n === '1' ? '1 server' : `${n} servers`}.`, subAdded: (n) => `${n} new.`,
  addToRule: 'Add to rule', newRule: 'New rule…', newRuleIn: (app) => `New rule, only in ${app}…`, newRuleVia: 'New rule with this exit…',
  editRuleOf: (name) => `Edit rule “${name}”…`, wholeSite: (x) => `All of ${x}`, onlySite: (x) => `Only ${x}`,
  copyAddress: 'Copy address', copied: 'Address copied.', seeTraffic: 'Show traffic', inFinder: 'Show in Finder', makeDefault: 'Make default exit',
  turnOn: 'Turn on', turnOff: 'Turn off', toTop: 'Move to top', actionsOf: (x) => `Actions for ${x}`, undo: 'Undo',
  nowVia: (x, exit) => `${x} now goes through “${exit}”.`, nowBlocked: (x) => `${x} is blocked.`,
  nowInRule: (x, rule) => `${x} was added to “${rule}”.`, ruleLifted: 'The rule moved up so that it is used.',
  ruleDeleted: (x) => `“${x}” was deleted.`, testing: (x) => `Testing ${x}…`, answered: (x, time) => `${x} responded in ${time}.`,
  look: 'Look and language', language: 'Language', theme: 'Theme', system: 'System', light: 'Light', dark: 'Dark',
  startup: 'Startup', loginItem: 'Open when you log in to macOS',
  service: 'Background service', serviceOK: 'Installed and running', removeService: 'Remove service',
  version: 'Masir version', thisVersion: (v) => `Version ${v}`, newVersion: (v) => `Version ${v} is ready`, aNewVersion: 'New version', lastCheck: (when) => `Last check: ${when}`,
  checkVersion: 'Check for a new version', updateApp: 'Update', updateSteps: 'After the download, Masir reopens and then updates its service.', downloading: (part) => `Downloading… ${part}`, restarting: 'Reopening…',
  removeServiceTitle: 'Remove the service?', removeServiceText: 'All exits disconnect. Your exits and rules stay.',
  welcome: 'Welcome to Masir', welcomeText: 'Masir installs a background service to route your apps. macOS asks for the administrator password once.',
  install: 'Install service', installing: 'Installing…', updateService: 'Update service', updateText: 'This version of Masir needs its new service. macOS asks for the administrator password.',
  stopped: 'The service does not respond', stoppedText: 'Install it again to fix this. Your exits and rules stay.', reinstall: 'Install again',
  openApp: 'Open Masir', quit: 'Quit',
  checkCert: 'Check certificate', certTitle: 'The server certificate is not verified', certText: 'If this is your company server and the fingerprint is right, you can trust it.',
  certOwner: 'Owner', certExpires: 'Valid until', certFingerprint: 'SHA-256 fingerprint', trust: 'Trust this server', details: 'Details',
  loading: 'Loading…',
  errors: {
    name_required: 'Enter a name.', interface_required: 'Choose a network card.', link_required: 'Enter a link.', file_required: 'Choose an .ovpn file.', wg_required: 'Choose a .conf file or paste its text.', wg_invalid: 'This WireGuard config is not valid.', wg_amnezia: 'This config is for AmneziaWG, which is not supported.',
    server_required: 'Enter the server address.', server_invalid: 'The server address is not valid.', dns_invalid: 'Enter an IP address or an https address.',
    link_invalid: 'This link is not supported.', link_network: 'The transport of this link is not supported.', link_unsafe: 'This config has an option that is not allowed.',
    download: 'The server list did not download.', ovpn_invalid: 'This .ovpn file is not valid.', ovpn_no_server: 'This file has no server address.', ovpn_tap: 'TAP mode is not supported.',
    ovpn_file_missing: 'This file needs another file. Use “Choose .ovpn file” and pick it next to its other files.', ovpn_pkcs12: 'PKCS#12 files are not supported.',
    sub_url: 'The subscription address must start with https://.', sub_empty: 'No servers were found at this address.', sub_refused: 'The provider did not accept this subscription. Check the link and its end date.', sub_devices: 'This subscription has its maximum number of devices. Remove one at your provider.', sub_exists: 'You already added this subscription.', sub_used: 'A rule uses a server of this subscription. Change that rule first.', sub_missing: 'This subscription does not exist any more.',
    lists_download: 'The new list did not download. Try again later.', site_invalid: 'This site or IP address is not valid.', rule_empty: 'Choose at least one app or site.', exit_missing: 'Choose an exit.',
    exit_used: 'A rule uses this exit. Change that rule first.', exit_default: 'This is the default exit. Change the default first.', exit_off: 'This exit is off.',
    signin_port: 'Another VPN app, such as FortiClient, uses the sign-in port. Close it.', signin_closed: 'The sign-in did not finish.', url_invalid: 'The sign-in page is not secure.',
    install_failed: 'The installation failed.', update_check: 'Masir could not look for a new version. Check the connection to GitHub.', update_download: 'The new version did not download. Try again.', update_place: 'Masir cannot be updated in this folder. Move it to Applications and open it again.', update_install: 'The new version was not installed. Masir is still the version before.', service_blocked: 'macOS blocked the service.', login_item: 'macOS did not accept this change.', engine: 'Masir could not start.', unknown: 'That did not work.', service: 'The service did not respond.',
  },
  live: {
    cert: 'The server certificate is not verified.', time: 'The server did not respond.', auth: 'The user name, password or code was not accepted.', name: 'The server address was not found.', refused: 'The server refused the connection.',
    other: 'The connection failed.', off: 'The exit of this rule is off.', network: 'There is no internet connection.', signin: 'The sign-in was not completed. Try again.',
  },
  bits: ['bps', 'Kbps', 'Mbps', 'Gbps'], bytes: ['B', 'KB', 'MB', 'GB', 'TB'],
}

export type Lang = 'fa' | 'en'
const saved = localStorage.getItem('lang')
export const lang: Lang = saved === 'fa' || saved === 'en' ? saved : navigator.languages.some((l) => l.startsWith('fa')) || Intl.DateTimeFormat().resolvedOptions().timeZone === 'Asia/Tehran' ? 'fa' : 'en'
export const t = lang === 'fa' ? fa : en

// A new language reloads the page: it changes the direction of everything.
export function setLang(next: Lang) {
  localStorage.setItem('lang', next)
  location.reload()
}

const locale = lang === 'fa' ? 'fa-IR' : 'en-GB'
const whole = new Intl.NumberFormat(locale, { maximumFractionDigits: 0 })
const tenth = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 })
export const num = (n: number) => whole.format(n)
export const percent = (n: number) => new Intl.NumberFormat(locale, { style: 'percent' }).format(n)
const relative = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
/** How long ago, in the largest unit that fits. */
export function ago(value: string): string {
  const minutes = Math.round((new Date(value).getTime() - Date.now()) / 60_000)
  if (minutes > -60) return relative.format(minutes, 'minute')
  if (minutes > -60 * 24) return relative.format(Math.round(minutes / 60), 'hour')
  return relative.format(Math.round(minutes / 1440), 'day')
}
export const date = (value: string) => new Intl.DateTimeFormat(locale, { dateStyle: 'medium' }).format(new Date(value))

function scale(value: number, step: number, units: string[], from: number): [string, string] {
  let unit = 0
  while (unit < units.length - 1 && (value >= step || unit < from)) {
    value /= step
    unit++
  }
  return [(value < 100 ? tenth : whole).format(value), units[unit]]
}

/** Speed in bits per second. Starts at kilobits: single bits only add noise. */
export const speed = (bytes: number) => scale(bytes * 8, 1000, t.bits, bytes === 0 ? 2 : 1)
export const speedText = (bytes: number) => speed(bytes).join(' ')
export const size = (bytes: number) => scale(bytes, 1000, t.bytes, bytes === 0 ? 2 : 1)
export const sizeText = (bytes: number) => size(bytes).join(' ')

/** Turns an engine message into words that help. The original stays in the details. */
export function liveError(message: string): string {
  const m = message.toLowerCase()
  if (m.includes('x509') || m.includes('certificate')) return t.live.cert
  if (m.includes('this exit is off')) return t.live.off
  if (/no such host|nxdomain|name error|empty result/.test(m)) return t.live.name
  if (/unreachable|no route to host|network is down|no available network/.test(m)) return t.live.network
  if (/refused|reset by peer/.test(m)) return t.live.refused
  if (m.includes('login was not completed')) return t.live.signin
  if (/authentication|credential|password|permission denied|login|auth_failed|auth-failed/.test(m)) return t.live.auth
  if (/timeout|timed out|deadline/.test(m)) return t.live.time
  return t.live.other
}
