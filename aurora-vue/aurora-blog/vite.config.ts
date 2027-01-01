import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'
import { createSvgIconsPlugin } from 'vite-plugin-svg-icons'
import AutoImport from 'unplugin-auto-import/vite'

export default defineConfig({
  plugins: [
    vue(),
    // Auto-import Vue Composition API (ref, computed, etc.) - lightweight
    AutoImport({
      imports: ['vue', 'vue-router', 'pinia'],
      dts: 'src/auto-imports.d.ts'
    }),
    // SVG sprite icon support - optimized for faster build
    createSvgIconsPlugin({
      iconDirs: [resolve(__dirname, 'src/icons/svg')],
      symbolId: 'icon-[name]',
      // Inject sprite at end of body for better loading
      inject: 'body-last',
      customDomId: '__svg_icon_dom__',
      // Skip CSS file generation to speed up build
      // Note: Icons are still available via <svg-icon> component
    })
  ],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src')
    },
    // Vite requires explicit alias for vue-i18n (replaces chainWebpack alias)
    dedupe: ['vue']
  },
  // 修复 tocbot/prismjs 等 UMD 库在 ESM 环境下 global 未定义的问题
  define: {
    global: 'globalThis'
  },
  css: {
    preprocessorOptions: {
      scss: {
        // silence deprecation warnings from legacy Sass
        silenceDeprecations: ['legacy-js-api']
      }
    }
  },
  server: {
    proxy: {
      '/api': {
        target: 'https://www.aqi125.cn',
        changeOrigin: true,
        // 本地联调可临时改为 http://localhost:8080 指向 Go 后端
      }
    }
  },
  build: {
    target: 'es2015',
    sourcemap: false,
    commonjsOptions: {
      // 忽略 UMD wrapper 中对 global/this 的依赖，让 Vite 正确处理
      ignoreTryCatch: false
    },
    rollupOptions: {
      output: {
        manualChunks(id: string) {
          // Vite 预加载辅助函数固定放入入口侧小块，避免被合并进按需加载的 mermaid 异步分块导致首屏预加载
          if (id.includes('preload-helper') || id.includes('modulepreload-polyfill')) {
            return 'vite-preload';
          }
          // Vue ecosystem - separate chunks for better caching
          if (id.includes('node_modules')) {
            // Vue core (reactivity, runtime-core, etc.)
            if (id.includes('vue/dist') || id.includes('@vue/')) {
              return 'vue-core';
            }
            // Vue Router
            if (id.includes('vue-router')) {
              return 'vue-router';
            }
            // Pinia
            if (id.includes('pinia')) {
              return 'pinia';
            }
            // Vue i18n
            if (id.includes('vue-i18n') || id.includes('@intlify/')) {
              return 'vue-i18n';
            }
            // Element Plus - separate chunk
            if (id.includes('element-plus')) {
              return 'element-plus';
            }
            // Mermaid 渲染插件不参与手动分包，交由动态 import() 自动生成独立异步 chunk
            if (id.includes('@agoose77/markdown-it-mermaid')) {
              return;
            }
            // Prism 代码高亮独立拆包（仅文章/关于页按需加载）
            if (id.includes('prismjs')) {
              return 'prism';
            }
            // Markdown processing
            if (id.includes('markdown-it') || id.includes('mavon-editor')) {
              return 'markdown';
            }
            // Tocbot
            if (id.includes('tocbot')) {
              return 'tocbot';
            }
            // Axios
            if (id.includes('axios')) {
              return 'axios';
            }
            // 其余第三方依赖（含 mermaid 渲染链路）交由构建器自动按动态/同步引用拆分，
            // 避免把 Mermaid 依赖提升到首屏预加载列表
          }
        }
      }
    }
  }
})
