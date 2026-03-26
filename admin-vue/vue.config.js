/**
 * vue配置
 *
 * author xiaoRui
 */
const { defineConfig } = require('@vue/cli-service')
module.exports = defineConfig({
  lintOnSave: false,
  productionSourceMap: false,
  publicPath:"/",
  outputDir:'dist',
  assetsDir:'assets',
  devServer: {
    port: 8000,
    host: '127.0.0.1',
    https: false,
    open: false,
    proxy: {
      // 匹配 /api 开头的请求
      "/api": {
        target: 'http://127.0.0.1:2000',
        changeOrigin: true,
        // 关闭 SSL 验证，避免证书问题
        secure: false,
        // WebSocket 支持
        ws: true
      }
    },
    client:{
      overlay: false // 关闭全屏报错 Uncaught runtime errors:
    }
  }
})