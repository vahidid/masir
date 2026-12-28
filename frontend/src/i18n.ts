const fa = {
  app: 'مسیر',
  overview: 'نمای کلی', exits: 'خروجی‌ها', rules: 'قانون‌ها', traffic: 'ترافیک زنده', settings: 'تنظیمات',
  on: 'روشن', off: 'خاموش', isOn: 'مسیر روشن است', isOff: 'مسیر خاموش است', starting: 'در حال روشن شدن…',
  toggle: 'روشن یا خاموش کردن مسیر',
  summary: (exits: string, rules: string) => `${exits} خروجی متصل · ${rules} قانون فعال`,
  connectedCount: (n: string) => `${n} خروجی متصل`,
  down: 'دانلود', up: 'آپلود', today: 'امروز', usedToday: 'مصرف امروز', speed: 'سرعت', total: 'مجموع',
  liveSpeed: 'سرعت لحظه‌ای', flow: 'مسیر برنامه‌ها', otherApps: 'بقیهٔ برنامه‌ها', unknownApp: 'برنامهٔ نامشخص', noTraffic: 'هنوز ترافیکی رد نشده است.',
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
  kindDirect: 'DNS دلخواه', kindInterface: 'کارت شبکه', kindV2ray: 'V2Ray / Xray', kindOpenvpn: 'OpenVPN', kindFortinet: 'FortiGate', kindOpenconnect: 'OpenConnect',
  name: 'نام', color: 'رنگ', colorN: (n: string) => `رنگ ${n}`, optional: '(اختیاری)',
  link: 'لینک اتصال یا نشانی اشتراک', links: (n: string) => `${n} سرور پیدا شد`,
  dns: 'نشانی DNS', dnsOptional: 'DNS این خروجی', card: 'کارت شبکه', noCards: 'کارت شبکهٔ دیگری وصل نیست.',
  pickFile: 'انتخاب فایل ‎.ovpn', dropFile: 'یا فایل را اینجا رها کن', changeFile: 'انتخاب فایل دیگر', fileSaved: 'فایل ذخیره شده است',
  server: 'نشانی سرور', username: 'نام کاربری', password: 'رمز عبور', passwordSaved: 'ذخیره شده', protocol: 'نوع سرور',
  more: 'تنظیمات بیشتر', realm: 'Realm', group: 'گروه', totp: 'کلید کد یک‌بارمصرف', totpHint: 'با این کلید، کد خودکار وارد می‌شود.',
  autoInternal: 'شبکهٔ داخلی شرکت خودکار از این VPN برود',
  oneTimeCode: 'کد یک‌بارمصرف', confirm: 'تأیید و اتصال',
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
  addToRule: 'افزودن به قانون', newRule: 'قانون جدید…', newRuleIn: (app: string) => `قانون جدید، فقط در \u2068${app}\u2069…`, newRuleVia: 'قانون جدید با این خروجی…',
  editRuleOf: (name: string) => `ویرایش قانون «\u2068${name}\u2069»…`, wholeSite: (x: string) => `کل \u2068${x}\u2069`, onlySite: (x: string) => `فقط \u2068${x}\u2069`,
  copyAddress: 'کپی نشانی', copied: 'نشانی کپی شد.', seeTraffic: 'دیدن ترافیک', inFinder: 'نمایش در Finder', makeDefault: 'خروجی پیش‌فرض شود',
  turnOn: 'روشن کردن', turnOff: 'خاموش کردن', toTop: 'بردن به بالای فهرست', actionsOf: (x: string) => `کارهای \u2068${x}\u2069`, undo: 'برگرداندن',
  nowVia: (x: string, exit: string) => `\u2068${x}\u2069 از «\u2068${exit}\u2069» می‌رود.`, nowBlocked: (x: string) => `\u2068${x}\u2069 مسدود شد.`,
  nowInRule: (x: string, rule: string) => `\u2068${x}\u2069 به قانون «\u2068${rule}\u2069» اضافه شد.`, ruleLifted: 'این قانون بالاتر رفت تا اجرا شود.',
  ruleDeleted: (x: string) => `قانون «\u2068${x}\u2069» حذف شد.`, testing: (x: string) => `تست \u2068${x}\u2069…`, answered: (x: string, time: string) => `\u2068${x}\u2069 در ${time} پاسخ داد.`,
  look: 'ظاهر و زبان', language: 'زبان', theme: 'پوسته', system: 'سیستم', light: 'روشن', dark: 'تیره',
  startup: 'شروع', loginItem: 'اجرا هنگام ورود به macOS',
  service: 'سرویس پس‌زمینه', serviceOK: 'نصب شده و فعال', removeService: 'حذف سرویس', version: 'نسخه',
  removeServiceTitle: 'سرویس حذف شود؟', removeServiceText: 'همهٔ خروجی‌ها قطع می‌شوند. خروجی‌ها و قانون‌ها می‌مانند.',
  welcome: 'به مسیر خوش آمدی', welcomeText: 'برای هدایت ترافیک برنامه‌ها، مسیر یک سرویس پس‌زمینه نصب می‌کند. macOS یک بار رمز مدیر را می‌پرسد.',
  install: 'نصب سرویس', installing: 'در حال نصب…', updateService: 'به‌روزرسانی سرویس', updateText: 'نسخهٔ جدید مسیر به سرویس جدید نیاز دارد. macOS رمز مدیر را می‌پرسد.',
  stopped: 'سرویس پاسخ نمی‌دهد', stoppedText: 'با نصب دوباره درست می‌شود. خروجی‌ها و قانون‌ها می‌مانند.', reinstall: 'نصب دوباره',
  openApp: 'باز کردن مسیر', quit: 'خروج',
  checkCert: 'بررسی گواهی', certTitle: 'گواهی سرور تأیید نشد', certText: 'اگر این سرور مال شرکت توست و اثر انگشت آن درست است، می‌توانی به آن اعتماد کنی.',
  certOwner: 'صاحب گواهی', certExpires: 'اعتبار تا', certFingerprint: 'اثر انگشت SHA-256', trust: 'اعتماد به این سرور', details: 'جزئیات',
  loading: 'در حال بارگذاری…',
  errors: {
    name_required: 'نام را بنویس.', interface_required: 'یک کارت شبکه انتخاب کن.', link_required: 'لینک را وارد کن.', file_required: 'فایل ‎.ovpn را انتخاب کن.',
    server_required: 'نشانی سرور را بنویس.', server_invalid: 'نشانی سرور درست نیست.', dns_invalid: 'یک IP یا نشانی https وارد کن.',
    link_invalid: 'این لینک شناخته نشد.', link_network: 'نوع انتقال این لینک پشتیبانی نمی‌شود.', link_unsafe: 'این کانفیگ گزینه‌ای دارد که اجازه ندارد.',
    download: 'فهرست سرورها دانلود نشد.', ovpn_invalid: 'این فایل ‎.ovpn درست نیست.', ovpn_no_server: 'در این فایل نشانی سرور نیست.', ovpn_tap: 'حالت TAP پشتیبانی نمی‌شود.',
    ovpn_file_missing: 'این فایل به فایل دیگری نیاز دارد. با دکمهٔ «انتخاب فایل» و از کنار همان فایل‌ها انتخابش کن.', ovpn_pkcs12: 'فایل PKCS#12 پشتیبانی نمی‌شود.',
    lists_download: 'فهرست تازه دانلود نشد. کمی بعد دوباره امتحان کن.', site_invalid: 'این سایت یا IP درست نیست.', rule_empty: 'دست‌کم یک برنامه یا سایت انتخاب کن.', exit_missing: 'یک خروجی انتخاب کن.',
    exit_used: 'یک قانون از این خروجی استفاده می‌کند. اول آن قانون را عوض کن.', exit_default: 'این خروجی پیش‌فرض است. اول پیش‌فرض را عوض کن.', exit_off: 'این خروجی خاموش است.',
    signin_port: 'یک برنامهٔ VPN دیگر، مثل FortiClient، پورت ورود را گرفته است. آن را ببند.', signin_closed: 'ورود کامل نشد.', url_invalid: 'صفحهٔ ورود امن نیست.',
    install_failed: 'نصب انجام نشد.', service_blocked: 'macOS جلوی اجرای سرویس را گرفت.', login_item: 'macOS این تغییر را نپذیرفت.', engine: 'مسیر روشن نشد.', unknown: 'انجام نشد.', service: 'سرویس پاسخ نداد.',
  } as Record<string, string>,
  live: {
    cert: 'گواهی سرور تأیید نشد.', time: 'سرور پاسخ نداد.', auth: 'نام کاربری، رمز یا کد پذیرفته نشد.', name: 'نشانی سرور پیدا نشد.', refused: 'سرور اتصال را نپذیرفت.',
    other: 'اتصال برقرار نشد.', off: 'خروجی این قانون خاموش است.', network: 'اینترنت در دسترس نیست.',
  },
  bits: ['بیت', 'کیلوبیت', 'مگابیت', 'گیگابیت'], bytes: ['بایت', 'کیلوبایت', 'مگابایت', 'گیگابایت', 'ترابایت'],
}

type Strings = typeof fa

const en: Strings = {
  app: 'Masir',
  overview: 'Overview', exits: 'Exits', rules: 'Rules', traffic: 'Live traffic', settings: 'Settings',
  on: 'On', off: 'Off', isOn: 'Masir is on', isOff: 'Masir is off', starting: 'Starting…',
  toggle: 'Turn Masir on or off',
  summary: (exits, rules) => `${exits} connected · ${rules} active rules`,
  connectedCount: (n) => `${n} connected`,
  down: 'Download', up: 'Upload', today: 'Today', usedToday: 'Used today', speed: 'Speed', total: 'Total',
  liveSpeed: 'Speed now', flow: 'Where apps go', otherApps: 'Other apps', unknownApp: 'Unknown app', noTraffic: 'No traffic yet.',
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
  kindDirect: 'Custom DNS', kindInterface: 'Network card', kindV2ray: 'V2Ray / Xray', kindOpenvpn: 'OpenVPN', kindFortinet: 'FortiGate', kindOpenconnect: 'OpenConnect',
  name: 'Name', color: 'Colour', colorN: (n) => `Colour ${n}`, optional: '(optional)',
  link: 'Share link or subscription address', links: (n) => `${n} servers found`,
  dns: 'DNS address', dnsOptional: 'DNS for this exit', card: 'Network card', noCards: 'No other network card is connected.',
  pickFile: 'Choose .ovpn file', dropFile: 'or drop the file here', changeFile: 'Choose another file', fileSaved: 'File is saved',
  server: 'Server address', username: 'User name', password: 'Password', passwordSaved: 'Saved', protocol: 'Server type',
  more: 'More settings', realm: 'Realm', group: 'Group', totp: 'One-time code key', totpHint: 'With this key, the code is filled in for you.',
  autoInternal: 'Send the company network through this VPN automatically',
  oneTimeCode: 'One-time code', confirm: 'Confirm and connect',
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
  addToRule: 'Add to rule', newRule: 'New rule…', newRuleIn: (app) => `New rule, only in ${app}…`, newRuleVia: 'New rule with this exit…',
  editRuleOf: (name) => `Edit rule “${name}”…`, wholeSite: (x) => `All of ${x}`, onlySite: (x) => `Only ${x}`,
  copyAddress: 'Copy address', copied: 'Address copied.', seeTraffic: 'Show traffic', inFinder: 'Show in Finder', makeDefault: 'Make default exit',
  turnOn: 'Turn on', turnOff: 'Turn off', toTop: 'Move to top', actionsOf: (x) => `Actions for ${x}`, undo: 'Undo',
  nowVia: (x, exit) => `${x} now goes through “${exit}”.`, nowBlocked: (x) => `${x} is blocked.`,
  nowInRule: (x, rule) => `${x} was added to “${rule}”.`, ruleLifted: 'The rule moved up so that it is used.',
  ruleDeleted: (x) => `“${x}” was deleted.`, testing: (x) => `Testing ${x}…`, answered: (x, time) => `${x} responded in ${time}.`,
  look: 'Look and language', language: 'Language', theme: 'Theme', system: 'System', light: 'Light', dark: 'Dark',
  startup: 'Startup', loginItem: 'Open when you log in to macOS',
  service: 'Background service', serviceOK: 'Installed and running', removeService: 'Remove service', version: 'Version',
  removeServiceTitle: 'Remove the service?', removeServiceText: 'All exits disconnect. Your exits and rules stay.',
  welcome: 'Welcome to Masir', welcomeText: 'Masir installs a background service to route your apps. macOS asks for the administrator password once.',
  install: 'Install service', installing: 'Installing…', updateService: 'Update service', updateText: 'This version of Masir needs its new service. macOS asks for the administrator password.',
  stopped: 'The service does not respond', stoppedText: 'Install it again to fix this. Your exits and rules stay.', reinstall: 'Install again',
  openApp: 'Open Masir', quit: 'Quit',
  checkCert: 'Check certificate', certTitle: 'The server certificate is not verified', certText: 'If this is your company server and the fingerprint is right, you can trust it.',
  certOwner: 'Owner', certExpires: 'Valid until', certFingerprint: 'SHA-256 fingerprint', trust: 'Trust this server', details: 'Details',
  loading: 'Loading…',
  errors: {
    name_required: 'Enter a name.', interface_required: 'Choose a network card.', link_required: 'Enter a link.', file_required: 'Choose an .ovpn file.',
    server_required: 'Enter the server address.', server_invalid: 'The server address is not valid.', dns_invalid: 'Enter an IP address or an https address.',
    link_invalid: 'This link is not supported.', link_network: 'The transport of this link is not supported.', link_unsafe: 'This config has an option that is not allowed.',
    download: 'The server list did not download.', ovpn_invalid: 'This .ovpn file is not valid.', ovpn_no_server: 'This file has no server address.', ovpn_tap: 'TAP mode is not supported.',
    ovpn_file_missing: 'This file needs another file. Use “Choose .ovpn file” and pick it next to its other files.', ovpn_pkcs12: 'PKCS#12 files are not supported.',
    lists_download: 'The new list did not download. Try again later.', site_invalid: 'This site or IP address is not valid.', rule_empty: 'Choose at least one app or site.', exit_missing: 'Choose an exit.',
    exit_used: 'A rule uses this exit. Change that rule first.', exit_default: 'This is the default exit. Change the default first.', exit_off: 'This exit is off.',
    signin_port: 'Another VPN app, such as FortiClient, uses the sign-in port. Close it.', signin_closed: 'The sign-in did not finish.', url_invalid: 'The sign-in page is not secure.',
    install_failed: 'The installation failed.', service_blocked: 'macOS blocked the service.', login_item: 'macOS did not accept this change.', engine: 'Masir could not start.', unknown: 'That did not work.', service: 'The service did not respond.',
  },
  live: {
    cert: 'The server certificate is not verified.', time: 'The server did not respond.', auth: 'The user name, password or code was not accepted.', name: 'The server address was not found.', refused: 'The server refused the connection.',
    other: 'The connection failed.', off: 'The exit of this rule is off.', network: 'There is no internet connection.',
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
  if (/authentication|credential|password|permission denied|login|auth_failed|auth-failed/.test(m)) return t.live.auth
  if (/timeout|timed out|deadline/.test(m)) return t.live.time
  return t.live.other
}
