import type { Locale } from '../i18n/ui';
import { REPO_URL } from './downloads';

export type LegalSlug = 'privacy' | 'terms' | 'support';

export interface LegalLink {
  label: string;
  href: string;
  external?: boolean;
}

export interface LegalSection {
  heading: string;
  paragraphs?: string[];
  bullets?: string[];
  links?: LegalLink[];
}

export interface LegalDocument {
  metaTitle: string;
  metaDescription: string;
  title: string;
  updatedAt?: string;
  intro: string;
  sections: LegalSection[];
}

export const SUPPORT_EMAIL = 'is.yuler@gmail.com';
export const ISSUES_URL = `${REPO_URL}/issues`;

export function getLegalDocument(
  slug: LegalSlug,
  lang: Locale,
  path: (p: string) => string,
): LegalDocument {
  if (slug === 'privacy') return privacyDoc(lang);
  if (slug === 'terms') return termsDoc(lang);
  return supportDoc(lang, path);
}

function privacyDoc(lang: Locale): LegalDocument {
  if (lang === 'zh') {
    return {
      metaTitle: '隐私政策 — Airvoice',
      metaDescription: 'Airvoice 隐私政策：不收集个人数据，局域网直连或端到端加密中继。',
      title: '隐私政策',
      updatedAt: '最后更新：2026 年 12 月 2 日',
      intro:
        'Airvoice 是一款将手机文字与语音输入发送到你个人电脑的开源工具。我们遵循最小权限原则，不要求注册账号，不收集、出售或共享任何个人数据。',
      sections: [
        {
          heading: '1. 我们不收集的数据',
          bullets: [
            '不要求注册或登录账号，不收集姓名、手机号、邮箱等身份信息。',
            '不接入任何第三方统计分析、广告归因或崩溃上报 SDK。',
            '不记录、上传或存储你输入的文字内容、剪贴板内容或快捷键操作。',
          ],
        },
        {
          heading: '2. 数据传输方式',
          paragraphs: [
            '局域网直连模式：手机与电脑在同一局域网内通过 WebSocket 直接通信，所有内容仅在你的本地网络中传输，不经过任何外部服务器。',
            '中继模式（可选）：当手机与电脑不在同一网络时，可通过官方中继（relay-airvoice.yuler.cc）或你自建的中继服务器连接。中继通信在发送前使用扫码配对密钥派生的 AES-256-GCM 密钥进行端到端加密，中继服务器仅在内存中转发密文，无法解密、读取或持久化存储你的消息。',
          ],
        },
        {
          heading: '3. 系统权限说明',
          bullets: [
            '相机权限：仅用于扫描电脑端生成的配对二维码，不会保存或上传任何照片与视频。',
            '本地网络权限：仅用于发现并连接同一局域网中运行 Airvoice 服务的电脑。',
          ],
        },
        {
          heading: '4. 本地存储与数据删除',
          paragraphs: [
            '应用偏好设置、快捷键配置与已配对设备的非敏感元数据保存在本机 UserDefaults 中；配对令牌与端到端加密密钥保存在系统钥匙串（Keychain）中。你可以随时在应用「设置」中删除已配对设备或卸载应用以彻底清除所有本地数据。',
          ],
        },
        {
          heading: '5. 联系我们',
          paragraphs: [
            '如果你对本隐私政策有任何疑问，请通过下方邮箱或 GitHub Issues 联系我们。',
          ],
          links: [
            { label: SUPPORT_EMAIL, href: `mailto:${SUPPORT_EMAIL}` },
            { label: 'GitHub Issues', href: ISSUES_URL, external: true },
          ],
        },
      ],
    };
  }

  if (lang === 'ja') {
    return {
      metaTitle: 'プライバシーポリシー — Airvoice',
      metaDescription: 'Airvoice のプライバシーポリシー：個人データを収集せず、ローカル通信または E2E 暗号化リレーを使用します。',
      title: 'プライバシーポリシー',
      updatedAt: '最終更新日：2026年12月2日',
      intro:
        'Airvoice はスマートフォンのテキスト・音声入力を自分の PC へ送信するオープンソースツールです。アカウント登録は不要で、個人データの収集・販売・共有は一切行いません。',
      sections: [
        {
          heading: '1. 収集しないデータ',
          bullets: [
            'アカウント登録不要。氏名・メールアドレス・電話番号などの個人情報は収集しません。',
            'サードパーティの解析・広告・トラッキング・クラッシュ収集 SDK を組み込んでいません。',
            '入力したテキスト、クリップボード内容、ショートカット操作を記録・保存しません。',
          ],
        },
        {
          heading: '2. 通信方式',
          paragraphs: [
            'LAN モード：スマートフォンと PC が同じローカルネットワーク上で WebSocket により直接通信します。外部サーバーは経由しません。',
            'リレーモード（任意）：異なるネットワーク間では、公式リレー（relay-airvoice.yuler.cc）またはセルフホストしたリレーを使用できます。すべての内容はペアリング鍵から派生した AES-256-GCM によりエンドツーエンド暗号化され、リレーサーバーはメモリ上で暗号文を転送するだけで復号・保存はできません。',
          ],
        },
        {
          heading: '3. 権限の利用目的',
          bullets: [
            'カメラ：PC 側のペアリング用 QR コード読み取りのみに使用し、画像や動画を保存・送信しません。',
            'ローカルネットワーク：同じ LAN 上の Airvoice PC サービスへの接続のみに使用します。',
          ],
        },
        {
          heading: '4. ローカル保存と削除',
          paragraphs: [
            '設定やショートカット構成は端末内の UserDefaults に、ペアリングトークンと暗号鍵はシステムのキーチェーンに保存されます。アプリの設定画面からペアリング済みデバイスを削除するか、アプリをアンインストールすることで完全に消去できます。',
          ],
        },
        {
          heading: '5. お問い合わせ',
          paragraphs: ['本ポリシーに関するお問い合わせは以下までご連絡ください。'],
          links: [
            { label: SUPPORT_EMAIL, href: `mailto:${SUPPORT_EMAIL}` },
            { label: 'GitHub Issues', href: ISSUES_URL, external: true },
          ],
        },
      ],
    };
  }

  return {
    metaTitle: 'Privacy Policy — Airvoice',
    metaDescription: 'Airvoice Privacy Policy: zero data collection, local LAN or end-to-end encrypted relay.',
    title: 'Privacy Policy',
    updatedAt: 'Last updated: December 2, 2026',
    intro:
      'Airvoice is an open-source companion tool for sending text and voice dictation from your phone to your computer. Airvoice requires no account and does not collect, sell, or share personal data.',
    sections: [
      {
        heading: '1. Data We Do Not Collect',
        bullets: [
          'No account registration or login is required; we do not collect names, email addresses, or identifiers.',
          'No third-party analytics, advertising, tracking, or crash-reporting SDKs are included.',
          'Your typed or dictated text, clipboard contents, and shortcut commands are never logged or stored on any server.',
        ],
      },
      {
        heading: '2. How Your Data Travels',
        paragraphs: [
          'LAN Mode: Your phone communicates directly with your computer over WebSocket on your local Wi-Fi network. No traffic leaves your local network.',
          'Relay Mode (Optional): When your phone and computer are on different networks, you may connect through the public relay (relay-airvoice.yuler.cc) or a self-hosted relay. Messages are end-to-end encrypted with AES-256-GCM using keys derived from your QR pairing key. The relay server only forwards encrypted payloads in memory and cannot read, log, or persist your content.',
        ],
      },
      {
        heading: '3. Device Permissions',
        bullets: [
          'Camera: Used solely to scan the pairing QR code displayed by Airvoice on your computer. No photos or videos are saved or uploaded.',
          'Local Network: Used solely to connect to Airvoice running on your computer over your local network.',
        ],
      },
      {
        heading: '4. Local Storage & Deletion',
        paragraphs: [
          'App preferences, shortcut presets, and non-sensitive device metadata are stored locally in UserDefaults. Pairing tokens and E2E encryption keys are stored in the iOS Keychain. You can remove any paired device in Settings or uninstall the app to erase all local data.',
        ],
      },
      {
        heading: '5. Contact',
        paragraphs: ['If you have questions about this Privacy Policy, please reach out:'],
        links: [
          { label: SUPPORT_EMAIL, href: `mailto:${SUPPORT_EMAIL}` },
          { label: 'GitHub Issues', href: ISSUES_URL, external: true },
        ],
      },
    ],
  };
}

function termsDoc(lang: Locale): LegalDocument {
  if (lang === 'zh') {
    return {
      metaTitle: '使用条款 — Airvoice',
      metaDescription: 'Airvoice 使用条款与开源许可说明。',
      title: '使用条款',
      updatedAt: '最后更新：2026 年 12 月 15 日',
      intro: '使用 Airvoice 移动客户端、桌面端、命令行工具或官方中继服务，即表示你同意以下条款。',
      sections: [
        {
          heading: '1. 软件许可',
          paragraphs: [
            'Airvoice 是免费开源软件，源代码基于 MIT 许可证发布。你可以免费下载、使用并在遵守许可证的前提下自行编译或部署。',
          ],
        },
        {
          heading: '2. 设备配对与信任责任',
          paragraphs: [
            'Airvoice 允许你通过扫码或配对链接连接到自己的电脑或自定义中继服务器。请仅扫描你本人拥有或完全信任的设备生成的配对二维码。',
          ],
        },
        {
          heading: '3. 公共中继合理使用',
          paragraphs: [
            '官方公共中继（relay-airvoice.yuler.cc）仅为演示与临时方便提供，免费开放并设有速率与每日配额限制，但不保证可用性或稳定性。请勿滥用或将其用于自动化批量传输；日常或对可靠性有要求时，请自行部署中继服务。',
          ],
        },
        {
          heading: '4. 免责声明',
          paragraphs: [
            '本软件及公共中继服务按「现状」提供，不附带任何明示或暗示的担保。在适用法律允许的最大范围内，开发者不对因使用或无法使用本软件导致的任何间接或附带损失承担责任。',
          ],
        },
        {
          heading: '5. 联系方式',
          links: [
            { label: SUPPORT_EMAIL, href: `mailto:${SUPPORT_EMAIL}` },
            { label: 'GitHub 仓库', href: REPO_URL, external: true },
          ],
        },
      ],
    };
  }

  if (lang === 'ja') {
    return {
      metaTitle: '利用規約 — Airvoice',
      metaDescription: 'Airvoice の利用規約およびライセンスについて。',
      title: '利用規約',
      updatedAt: '最終更新日：2026年12月15日',
      intro: 'Airvoice のモバイルアプリ、デスクトップアプリ、CLI、または公式リレーを利用することで、以下の規約に同意したものとみなされます。',
      sections: [
        {
          heading: '1. ライセンス',
          paragraphs: [
            'Airvoice は MIT ライセンスのもとで公開されている無料のオープンソースソフトウェアです。',
          ],
        },
        {
          heading: '2. ペアリングとセキュリティ責任',
          paragraphs: [
            'QR コードまたはペアリングリンクは、ご自身が管理または信頼するコンピュータおよびリレーサーバーに対してのみ使用してください。',
          ],
        },
        {
          heading: '3. 公開リレーの適正利用',
          paragraphs: [
            '公式の公開リレー（relay-airvoice.yuler.cc）はデモおよび一時的な便宜のために無料提供されており、レート制限と日次上限がありますが、可用性・安定性は保証されません。過度な負荷をかける利用は避け、日常利用や信頼性を重視する場合はセルフホストしてください。',
          ],
        },
        {
          heading: '4. 免責事項',
          paragraphs: [
            '本ソフトウェアおよびリレーサービスは「現状のまま」提供され、明示または黙示を問わず一切の保証を行いません。',
          ],
        },
        {
          heading: '5. お問い合わせ',
          links: [
            { label: SUPPORT_EMAIL, href: `mailto:${SUPPORT_EMAIL}` },
            { label: 'GitHub リポジトリ', href: REPO_URL, external: true },
          ],
        },
      ],
    };
  }

  return {
    metaTitle: 'Terms of Use — Airvoice',
    metaDescription: 'Terms of Use for Airvoice apps and optional relay service.',
    title: 'Terms of Use',
    updatedAt: 'Last updated: December 15, 2026',
    intro: 'By using the Airvoice mobile app, desktop app, CLI, or optional relay service, you agree to these terms.',
    sections: [
      {
        heading: '1. License',
        paragraphs: [
          'Airvoice is free and open-source software released under the MIT License. You may download, use, and self-host it in accordance with the license.',
        ],
      },
      {
        heading: '2. Pairing & Trust',
        paragraphs: [
          'Airvoice connects your phone to a computer or custom relay specified by a QR code or pairing link. Only pair with computers and relay servers that you own or trust.',
        ],
      },
      {
        heading: '3. Fair Use of Public Relay',
        paragraphs: [
          'The optional public relay (relay-airvoice.yuler.cc) is provided free of charge for demos and temporary convenience, with rate and daily quota limits. Availability and reliability are not guaranteed. Do not abuse it for automated bulk traffic; self-host for daily or reliability-sensitive use.',
        ],
      },
      {
        heading: '4. Disclaimer',
        paragraphs: [
          'Airvoice and its optional relay service are provided "as is", without warranty of any kind. To the maximum extent permitted by law, the developer is not liable for any indirect or incidental damages arising from use of the software.',
        ],
      },
      {
        heading: '5. Contact',
        links: [
          { label: SUPPORT_EMAIL, href: `mailto:${SUPPORT_EMAIL}` },
          { label: 'GitHub Repository', href: REPO_URL, external: true },
        ],
      },
    ],
  };
}

function supportDoc(lang: Locale, path: (p: string) => string): LegalDocument {
  if (lang === 'zh') {
    return {
      metaTitle: '技术支持 — Airvoice',
      metaDescription: 'Airvoice 常见问题排查、文档入口与技术支持联系方式。',
      title: '技术支持',
      intro: '遇到配对、连接或权限问题？先查看下方常见排查步骤，或直接通过邮件与 GitHub Issues 联系我们。',
      sections: [
        {
          heading: '常见问题排查',
          bullets: [
            '无法连接电脑：请确认电脑端 Airvoice（桌面端或 CLI）正在运行，且手机已授予「本地网络」权限；如果不在同一 Wi-Fi，请在电脑端开启中继模式（Relay）后重新扫码。',
            'macOS 无法自动粘贴：在 macOS「系统设置 → 隐私与安全性 → 辅助功能」中勾选 Airvoice（或你的终端应用），重启后即可自动模拟粘贴。',
            '相机无法扫码：请在 iOS「设置 → Airvoice」中开启相机权限，或使用扫描页底部的「粘贴配对链接」。',
          ],
        },
        {
          heading: '使用文档',
          links: [
            { label: '快速开始', href: path('/docs/quick-start/') },
            { label: '中继模式指南', href: path('/docs/relay-mode/') },
            { label: '系统依赖说明', href: path('/docs/platform-deps/') },
          ],
        },
        {
          heading: '联系支持',
          paragraphs: [
            '反馈 Bug 时，欢迎在 App「设置 → 关于」中点击复制版本号与系统信息一并附上。',
          ],
          links: [
            { label: `发送邮件：${SUPPORT_EMAIL}`, href: `mailto:${SUPPORT_EMAIL}` },
            { label: '提交 GitHub Issue', href: ISSUES_URL, external: true },
          ],
        },
      ],
    };
  }

  if (lang === 'ja') {
    return {
      metaTitle: 'サポート — Airvoice',
      metaDescription: 'Airvoice のトラブルシューティング、ドキュメント、お問い合わせ先。',
      title: 'サポート',
      intro: 'ペアリング、接続、権限でお困りの場合は、以下のチェック項目をご確認いただくか、メールまたは GitHub Issues までご連絡ください。',
      sections: [
        {
          heading: 'トラブルシューティング',
          bullets: [
            'PC に接続できない：PC 側で Airvoice（デスクトップ版または CLI）が起動していること、iOS で「ローカルネットワーク」権限が許可されていることを確認してください。別ネットワークの場合はリレーモード（Relay）を有効にして再スキャンしてください。',
            'macOS で自動ペーストされない：「システム設定 → プライバシーとセキュリティ → アクセシビリティ」で Airvoice を許可してください。',
            'QR コードを読み取れない：iOS の「設定 → Airvoice」でカメラ権限をオンにするか、スキャン画面の「ペアリングリンクを貼り付け」をご利用ください。',
          ],
        },
        {
          heading: 'ドキュメント',
          links: [
            { label: 'クイックスタート', href: path('/docs/quick-start/') },
            { label: 'リレーモード', href: path('/docs/relay-mode/') },
            { label: 'プラットフォーム依存関係', href: path('/docs/platform-deps/') },
          ],
        },
        {
          heading: 'お問い合わせ',
          paragraphs: [
            '不具合報告の際は、アプリの「設定 → このアプリについて」からバージョン情報をコピーして添えていただけると助かります。',
          ],
          links: [
            { label: `メール：${SUPPORT_EMAIL}`, href: `mailto:${SUPPORT_EMAIL}` },
            { label: 'GitHub Issues', href: ISSUES_URL, external: true },
          ],
        },
      ],
    };
  }

  return {
    metaTitle: 'Support — Airvoice',
    metaDescription: 'Airvoice troubleshooting, documentation, and support contact.',
    title: 'Support',
    intro: 'Need help pairing or connecting your phone to your computer? Check the quick tips below or reach out directly.',
    sections: [
      {
        heading: 'Troubleshooting',
        bullets: [
          'Cannot connect to computer: Make sure Airvoice (Desktop app or CLI) is running on your computer and Local Network permission is enabled on iOS. If your devices are on different networks, enable Relay mode on your computer and scan again.',
          'macOS does not auto-paste: Grant Accessibility permission to Airvoice (or your terminal app) in macOS System Settings → Privacy & Security → Accessibility.',
          'Camera cannot scan QR code: Enable Camera permission in iOS Settings → Airvoice, or tap "Paste Pairing Link" on the scanner screen.',
        ],
      },
      {
        heading: 'Documentation',
        links: [
          { label: 'Quick Start', href: path('/docs/quick-start/') },
          { label: 'Relay Mode Guide', href: path('/docs/relay-mode/') },
          { label: 'Platform Dependencies', href: path('/docs/platform-deps/') },
        ],
      },
      {
        heading: 'Contact Support',
        paragraphs: [
          'When reporting an issue, you can tap the version card in Settings → About inside the app to copy diagnostic version info.',
        ],
        links: [
          { label: `Email: ${SUPPORT_EMAIL}`, href: `mailto:${SUPPORT_EMAIL}` },
          { label: 'Open a GitHub Issue', href: ISSUES_URL, external: true },
        ],
      },
    ],
  };
}
