import { Config } from '@remotion/cli/config';

// Audio, voice clips and the QR code live in website/public so Studio and the website Player share one copy.
Config.setPublicDir('../website/public');
