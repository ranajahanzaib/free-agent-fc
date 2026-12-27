import type { NextConfig } from 'next';
const config: NextConfig = {
  transpilePackages: ['@freeagent/ui', '@freeagent/config', '@freeagent/api-client'],
};
export default config;
