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
  waiting: string;
  connecting: string;
  connected: string;
  relayOfficial: string;
  remoteVoice: string;
  pairTitle: string;
  pairSubtitle: string;
  voiceTag: string;
  disconnect: string;
  notesTitle: string;
  cancel: string;
  scan: string;
  scanTopHint: string;
  scanHint: string;
  pasteLink: string;
  placeholder: string;
  auto: string;
  remote: string;
  send: string;
  returnKey: string;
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
  host: 'MacBook'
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
    waiting: 'Waiting for phone',
    connecting: 'Connecting…',
    connected: 'Connected',
    relayOfficial: 'Official',
    remoteVoice: 'Remote Voice',
    pairTitle: 'Pair Device',
    pairSubtitle: 'Scan QR code with Airvoice mobile',
    voiceTag: 'Voice',
    disconnect: 'Disconnect',
    notesTitle: 'Notes',
    cancel: 'Cancel',
    scan: 'Scan Desktop QR Code',
    scanTopHint: 'Find nearby barcodes.',
    scanHint: 'Align QR code within the frame',
    pasteLink: 'Paste Pairing Link',
    placeholder: 'Type here, or tap the keyboard mic for voice input…',
    auto: 'Auto',
    remote: 'Remote',
    send: 'Send',
    returnKey: 'return',
    listening: 'Listening…',
    lan: 'LAN only',
    editorTitle: 'Release notes',
    editorDate: 'October 3, 2026',
    editorLine: 'Build 0.6.35 passed every check on CI.',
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
    waiting: '等待手机连接',
    connecting: '连接中…',
    connected: '已连接',
    relayOfficial: '官方',
    remoteVoice: '远程语音',
    pairTitle: '配对设备',
    pairSubtitle: '用手机 Airvoice 扫码',
    voiceTag: '语音',
    disconnect: '断开连接',
    notesTitle: '备忘录',
    cancel: '取消',
    scan: '扫描桌面端二维码',
    scanTopHint: '正在识别附近二维码',
    scanHint: '将二维码置于框内',
    pasteLink: '粘贴配对链接',
    placeholder: '在此输入，或点键盘麦克风语音输入…',
    auto: '自动',
    remote: '远程',
    send: '发送',
    returnKey: '换行',
    listening: '正在聆听…',
    lan: '仅局域网',
    editorTitle: '发布说明',
    editorDate: '2026年10月3日',
    editorLine: '构建 0.6.35 已通过 CI 的全部检查。',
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
    waiting: 'スマホ接続待ち',
    connecting: '接続中…',
    connected: '接続済み',
    relayOfficial: '公式',
    remoteVoice: 'リモート音声',
    pairTitle: 'デバイスを接続',
    pairSubtitle: 'スマホの Airvoice で読取',
    voiceTag: '音声',
    disconnect: '切断',
    notesTitle: 'メモ',
    cancel: 'キャンセル',
    scan: 'デスクトップ QR をスキャン',
    scanTopHint: '近くのバーコードを検索中',
    scanHint: 'QR コードを枠内に合わせてください',
    pasteLink: 'ペアリングリンクを貼付',
    placeholder: 'ここに入力、またはキーボードのマイクで音声入力…',
    auto: '自動',
    remote: 'リモート',
    send: '送信',
    returnKey: '改行',
    listening: '聞き取り中…',
    lan: 'LANのみ',
    editorTitle: 'リリースノート',
    editorDate: '2026年10月3日',
    editorLine: 'ビルド 0.6.35 はCIの全チェックに合格しました。',
    accent: { hook: ['速い'], install: ['実行'], pair: ['ペアリング'], dictate: ['PC'], local: ['クラウドなし', 'アカウント不要'], platforms: ['どこでも'] }
  }
};
