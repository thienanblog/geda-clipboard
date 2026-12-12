import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  build: {
    // The app runs in the system web view, so both engines are listed.
    // macOS 13, the oldest release supported, shipped with Safari 16.1, while
    // Vite's default target starts at 16.4; a build without this can emit
    // syntax that leaves the window blank there and works on every newer Mac.
    // Edge stands for WebView2 on Windows, which updates itself.
    target: ['safari16.1', 'edge111']
  }
})
