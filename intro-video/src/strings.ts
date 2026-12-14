export const LANGS = ['en', 'zh', 'ja'] as const;
export type Lang = (typeof LANGS)[number];

type Copy = {
  hook: [string, string];
  install: string;
  pair: string;
  dictate: string;
  local: string;
  platforms: string;
  name: string;
  tagline: string;
  url: string;
  repo: string;
  spoken: string;
  host: string;
  connecting: string;
  connected: string;
  scan: string;
  placeholder: string;
  send: string;
  listening: string;
  lan: string;
  editorTitle: string;
  editorDate: string;
  editorLine: string;
  /** Highlighted words (exact word for spaced text, substring for CJK). */
  accent: { hook: string[]; install: string[]; pair: string[]; dictate: string[]; local: string[]; platforms: string[] };
};

const shared = {
  name: 'Airvoice',
  url: 'airvoice.yuler.cc',
  repo: 'github.com/yuler/airvoice',
  host: 'MacBook-Pro'
};

export const copies: Record<Lang, Copy> = {
  en: {
    ...shared,
    hook: ['Typing is slow.', "Talking isn't."],
    install: 'Install. Run.',
    pair: 'Scan. Paired.',
    dictate: 'Speak on your phone. It types on your PC.',
    local: 'Local network. No cloud. No account.',
    platforms: 'Works everywhere.',
    tagline: 'Talk to your devices. Simply.',
    spoken: 'Hey team, the release build is ready for review.',
    connecting: 'Connecting…',
    connected: 'Connected',
    scan: 'Scan the QR code',
    placeholder: 'Type here, or use the keyboard mic…',
    send: 'Send to Desktop',
    listening: 'Listening…',
    lan: 'LAN only',
    editorTitle: 'Release notes',
    editorDate: 'October 3, 2026',
    editorLine: 'Build 0.4.0 passed every check on CI.',
    accent: { hook: ['Talking'], install: ['Run'], pair: ['Paired'], dictate: ['PC'], local: ['No'], platforms: ['everywhere'] }
  },
  zh: {
    ...shared,
    hook: ['打字太慢。', '说话更快。'],
    install: '安装，运行。',
    pair: '扫码，配对。',
    dictate: '对手机说话，电脑自动输入。',
    local: '局域网直连，无云端，无账号。',
    platforms: '全平台可用。',
    tagline: '对设备说话，就这么简单。',
    spoken: '大家好，发布版本已经准备好，可以开始评审了。',
    connecting: '连接中…',
    connected: '已连接',
    scan: '扫描二维码',
    placeholder: '在此输入，或使用键盘麦克风…',
    send: '发送到电脑',
    listening: '正在聆听…',
    lan: '仅局域网',
    editorTitle: '发布说明',
    editorDate: '2026年10月3日',
    editorLine: '构建 0.4.0 已通过 CI 的全部检查。',
    accent: { hook: ['更快'], install: ['运行'], pair: ['配对'], dictate: ['电脑'], local: ['无云端', '无账号'], platforms: ['全平台'] }
  },
  ja: {
    ...shared,
    hook: ['入力は遅い。', '話すほうが速い。'],
    install: 'インストール。実行。',
    pair: 'スキャン。ペアリング。',
    dictate: 'スマホに話すと、PCに入力される。',
    local: 'ローカルネットワーク。クラウドなし。アカウント不要。',
    platforms: 'どこでも使える。',
    tagline: 'デバイスに話しかけるだけ。',
    spoken: 'チームの皆さん、リリースビルドの準備ができました。レビューをお願いします。',
    connecting: '接続中…',
    connected: '接続済み',
    scan: 'QRコードをスキャン',
    placeholder: 'ここに入力、またはキーボードのマイクを使用…',
    send: 'デスクトップに送信',
    listening: '聞き取り中…',
    lan: 'LANのみ',
    editorTitle: 'リリースノート',
    editorDate: '2026年10月3日',
    editorLine: 'ビルド 0.4.0 はCIの全チェックに合格しました。',
    accent: { hook: ['速い'], install: ['実行'], pair: ['ペアリング'], dictate: ['PC'], local: ['クラウドなし', 'アカウント不要'], platforms: ['どこでも'] }
  }
};
