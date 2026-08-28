// Learn more: https://docs.expo.dev/guides/customizing-metro
const { getDefaultConfig } = require('expo/metro-config');

const config = getDefaultConfig(__dirname);

// expo-sqlite backs the localStorage polyfill with a WebAssembly build on web.
// Metro only bundles .wasm if it is registered as an asset extension.
config.resolver.assetExts.push('wasm');

module.exports = config;
