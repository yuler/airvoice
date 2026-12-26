import type { Translator } from './utils';

export function headerMessages(t: Translator) {
  return {
    docs: t('nav.docs'),
    download: t('nav.download'),
    menu: t('nav.menu'),
    language: t('nav.language'),
    toggleTheme: t('nav.toggleTheme'),
  };
}

export function heroMessages(t: Translator) {
  return {
    title: t('hero.title'),
    subtitle: t('hero.subtitle'),
    download: t('hero.download'),
    downloadMacos: t('hero.downloadMacos'),
    downloadWindows: t('hero.downloadWindows'),
    downloadLinux: t('hero.downloadLinux'),
    downloadAndroid: t('hero.downloadAndroid'),
    installIos: t('hero.installIos'),
    docs: t('hero.docs'),
    allPlatforms: t('hero.allPlatforms'),
    pcAlsoNeeded: t('hero.pcAlsoNeeded'),
    points: [t('hero.point.local'), t('hero.point.noAccount'), t('hero.point.noCloud')],
    watch: t('hero.watch'),
    videoTitle: t('hero.videoTitle'),
    videoLoading: t('hero.videoLoading'),
    closeVideo: t('hero.closeVideo'),
    demo: {
      log: {
        title: t('hero.demo.title'),
        caption: t('hero.demo.caption'),
        play: t('hero.demo.play'),
        pause: t('hero.demo.pause'),
        replay: t('hero.demo.replay'),
        progress: t('hero.demo.progress'),
        steps: {
          openMac: t('hero.demo.step.openMac'),
          scanQr: t('hero.demo.step.scanQr'),
          paired: t('hero.demo.step.paired'),
          dictate: t('hero.demo.step.dictate'),
          paste: t('hero.demo.step.paste'),
        },
        values: {
          qrReady: t('hero.demo.val.qrReady'),
          scanning: t('hero.demo.val.scanning'),
          lan: t('hero.demo.val.lan'),
          voice: t('hero.demo.val.voice'),
          pasted: t('hero.demo.val.pasted'),
        },
      },
      scene: {
        mac: {
          waiting: t('hero.demo.mac.waiting'),
          connected: t('hero.demo.mac.connected'),
          relay: t('hero.demo.mac.relay'),
          relayOfficial: t('hero.demo.mac.relayOfficial'),
          remoteVoice: t('hero.demo.mac.remoteVoice'),
          pairTitle: t('hero.demo.mac.pairTitle'),
          pairSubtitle: t('hero.demo.mac.pairSubtitle'),
          deviceName: t('hero.demo.mac.deviceName'),
          voiceTag: t('hero.demo.mac.voiceTag'),
          disconnect: t('hero.demo.mac.disconnect'),
          notesTitle: t('hero.demo.mac.notesTitle'),
          notesDate: t('hero.demo.mac.notesDate'),
          notesHint: t('hero.demo.mac.notesHint'),
          sampleText: t('hero.demo.sampleText'),
        },
        phone: {
          cancel: t('hero.demo.phone.cancel'),
          scanTitle: t('hero.demo.phone.scanTitle'),
          scanTopHint: t('hero.demo.phone.scanTopHint'),
          scanHint: t('hero.demo.phone.scanHint'),
          pasteLink: t('hero.demo.phone.pasteLink'),
          connectedMac: t('hero.demo.phone.connectedMac'),
          placeholder: t('hero.demo.phone.placeholder'),
          auto: t('hero.demo.phone.auto'),
          remote: t('hero.demo.phone.remote'),
          send: t('hero.demo.phone.send'),
          sent: t('hero.demo.phone.sent'),
          returnKey: t('hero.demo.phone.returnKey'),
          sampleText: t('hero.demo.sampleText'),
        },
      },
    },
  };
}

export function howItWorksMessages(t: Translator) {
  return {
    title: t('howItWorks.title'),
    subtitle: t('howItWorks.subtitle'),
    diagram: {
      lan: t('howItWorks.diagram.lan'),
      lanDesc: t('howItWorks.diagram.lanDesc'),
      relay: t('howItWorks.diagram.relay'),
      relayDesc: t('howItWorks.diagram.relayDesc'),
      sampleText: t('howItWorks.diagram.sampleText'),
    },
    selfHost: t('howItWorks.selfHost'),
    selfHostAnchor: t('howItWorks.selfHostAnchor'),
    steps: [
      t('howItWorks.step1.title'),
      t('howItWorks.step2.title'),
      t('howItWorks.step3.title'),
    ],
  };
}

export function downloadMessages(t: Translator) {
  return {
    title: t('download.title'),
    subtitle: t('download.subtitle'),
    latest: t('download.latest'),
    pc: t('download.pc'),
    osTabs: t('download.osTabs'),
    desktopApp: t('download.desktopApp'),
    desktopDesc: t('download.desktopDesc'),
    macosHint: t('download.macosHint'),
    downloadMacos: t('download.downloadMacos'),
    downloadWindows: t('download.downloadWindows'),
    downloadLinux: t('download.downloadLinux'),
    format: t('download.format'),
    arch: t('download.arch'),
    cli: t('download.cli'),
    cliDesc: t('download.cliDesc'),
    downloadCliWindows: t('download.downloadCliWindows'),
    copy: t('download.copy'),
    copied: t('download.copied'),
    onPhoneHint: t('download.onPhoneHint'),
    copyLink: t('download.copyLink'),
    mobile: t('download.mobile'),
    mobileDesc: t('download.mobileDesc'),
    androidDesc: t('download.androidDesc'),
    downloadApk: t('download.downloadApk'),
    iosDesc: t('download.iosDesc'),
    installIos: t('download.installIos'),
    iosSource: t('download.iosSource'),
  };
}

export function featuresMessages(t: Translator) {
  return {
    title: t('features.title'),
    pairing: { title: t('features.pairing.title'), desc: t('features.pairing.desc') },
    sync: { title: t('features.sync.title'), desc: t('features.sync.desc') },
    secure: { title: t('features.secure.title'), desc: t('features.secure.desc') },
    cli: { title: t('features.cli.title'), desc: t('features.cli.desc') },
    desktop: { title: t('features.desktop.title'), desc: t('features.desktop.desc') },
  };
}

export function footerMessages(t: Translator) {
  return {
    tagline: t('footer.tagline'),
    rights: t('footer.rights'),
    product: t('footer.product'),
    resources: t('footer.resources'),
    downloadPc: t('footer.downloadPc'),
    downloadMobile: t('footer.downloadMobile'),
    releases: t('footer.releases'),
    documentation: t('footer.documentation'),
    quickStart: t('footer.quickStart'),
    architecture: t('footer.architecture'),
    legal: t('footer.legal'),
    support: t('footer.support'),
    privacy: t('footer.privacy'),
    terms: t('footer.terms'),
  };
}

export function liveTrafficMessages(t: Translator) {
  return {
    title: t('live.title'),
    subtitle: t('live.subtitle'),
    liveBadge: t('live.liveBadge'),
    messages24h: t('live.messages24h'),
    conversationsOnline: t('live.conversationsOnline'),
    unavailable: t('live.unavailable'),
    exchange: t('live.exchange'),
    history: t('live.history'),
    minute: t('live.minute'),
    toHost: t('live.toHost'),
    toClient: t('live.toClient'),
    interactHint: t('live.interactHint'),
    peak: t('live.peak'),
    minutesAgo: t('live.minutesAgo'),
    now: t('live.now'),
  };
}

export function docsMessages(t: Translator) {
  return {
    tocTitle: t('docs.toc.title'),
    backToTop: t('docs.toc.backToTop'),
    prev: t('docs.pagination.prev'),
    next: t('docs.pagination.next'),
    sidebarToggle: t('docs.sidebar.toggle'),
    overview: t('docs.sidebar.overview'),
    guide: t('docs.sidebar.guide'),
    background: t('docs.sidebar.background'),
    quickStart: t('docs.sidebar.quickStart'),
    relayMode: t('docs.sidebar.relayMode'),
    development: t('docs.sidebar.development'),
    architecture: t('docs.sidebar.architecture'),
    platformDeps: t('docs.sidebar.platformDeps'),
  };
}

export type HeaderMessages = ReturnType<typeof headerMessages>;
export type HeroMessages = ReturnType<typeof heroMessages>;
export type HowItWorksMessages = ReturnType<typeof howItWorksMessages>;
export type DownloadMessages = ReturnType<typeof downloadMessages>;
export type FeaturesMessages = ReturnType<typeof featuresMessages>;
export type FooterMessages = ReturnType<typeof footerMessages>;
export type LiveTrafficMessages = ReturnType<typeof liveTrafficMessages>;
export type DocsMessages = ReturnType<typeof docsMessages>;
