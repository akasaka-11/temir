const path = require('path');
const { getDefaultConfig } = require('expo/metro-config');

const config = getDefaultConfig(__dirname);

// Bundle Drizzle migration files.
config.resolver.sourceExts.push('sql');

// Web: expo-sqlite runs SQLite as WebAssembly in a worker.
if (!config.resolver.assetExts.includes('wasm')) {
  config.resolver.assetExts.push('wasm');
}

// Web: use our wrapper around expo-sqlite's file system layer (explained in the wrapper).
const vfsWrapper = path.join(__dirname, 'web', 'AccessHandlePoolVFS.js');
config.resolver.resolveRequest = (context, moduleName, platform) => {
  if (moduleName === './wa-sqlite/AccessHandlePoolVFS') return { type: 'sourceFile', filePath: vfsWrapper };
  return context.resolveRequest(context, moduleName, platform);
};

// Web: SQLite needs SharedArrayBuffer, which browsers enable only for cross-origin isolated pages.
// The same headers are set for production hosting in vercel.json.
const enhanceMiddleware = config.server.enhanceMiddleware;
config.server.enhanceMiddleware = (middleware, metroServer) => {
  const enhanced = enhanceMiddleware ? enhanceMiddleware(middleware, metroServer) : middleware;
  return (req, res, next) => {
    res.setHeader('Cross-Origin-Embedder-Policy', 'require-corp');
    res.setHeader('Cross-Origin-Opener-Policy', 'same-origin');
    return enhanced(req, res, next);
  };
};

module.exports = config;
