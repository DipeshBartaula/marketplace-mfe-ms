import path from 'node:path'
import fs from 'node:fs'
import { fileURLToPath } from 'node:url'
import { createRequire } from 'node:module'
import webpack from 'webpack'
import HtmlWebpackPlugin from 'html-webpack-plugin'
import CopyWebpackPlugin from 'copy-webpack-plugin'
import { VueLoaderPlugin } from 'vue-loader'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const require = createRequire(import.meta.url)
const packageName = require('./package.json').name
const dotEnvPath = path.resolve(__dirname, '.env')
const dotEnvValues = fs.existsSync(dotEnvPath)
  ? Object.fromEntries(
      fs
        .readFileSync(dotEnvPath, 'utf8')
        .split('\n')
        .map((line) => line.trim())
        .filter((line) => line && !line.startsWith('#') && line.includes('='))
        .map((line) => {
          const index = line.indexOf('=')
          const key = line.slice(0, index).trim()
          const value = line.slice(index + 1).trim().replace(/^['"]|['"]$/g, '')
          return [key, value]
        }),
    )
  : {}
const env = { ...dotEnvValues, ...process.env }
const appConfig = {
  OIDC_AUTHORITY: env.OIDC_AUTHORITY ?? '',
  OIDC_CLIENT_ID: env.OIDC_CLIENT_ID ?? '',
  OIDC_REDIRECT_URI: env.OIDC_REDIRECT_URI ?? 'http://localhost:7000/auth/callback',
  OIDC_POST_LOGOUT_REDIRECT_URI: env.OIDC_POST_LOGOUT_REDIRECT_URI ?? 'http://localhost:7000/',
  OIDC_SCOPE: env.OIDC_SCOPE ?? 'openid profile email',
  OIDC_CHANGE_PASSWORD_URL: env.OIDC_CHANGE_PASSWORD_URL ?? '',
}

export default {
  entry: path.resolve(__dirname, 'src/main.ts'),
  output: {
    path: path.resolve(__dirname, 'dist'),
    filename: 'assets/[name].[contenthash:8].js',
    chunkFilename: 'assets/[name].[contenthash:8].js',
    publicPath: 'auto',
    library: `${packageName}-[name]`,
    libraryTarget: 'umd',
    chunkLoadingGlobal: `webpackJsonp_${packageName}`,
    globalObject: 'window',
    clean: true,
  },
  resolve: {
    extensions: ['.ts', '.js', '.vue', '.json'],
    alias: {
      '@': path.resolve(__dirname, 'src'),
      vue$: 'vue/dist/vue.esm-bundler.js',
    },
  },
  module: {
    rules: [
      { test: /\.vue$/, loader: 'vue-loader' },
      {
        test: /\.ts$/,
        exclude: /node_modules/,
        use: [
          { loader: 'ts-loader', options: { appendTsSuffixTo: [/\.vue$/], transpileOnly: true } },
        ],
      },
      { test: /\.css$/, use: ['style-loader', 'css-loader', 'postcss-loader'] },
      {
        test: /\.(png|jpe?g|gif|svg|ico|webp)$/i,
        type: 'asset/resource',
        generator: { filename: 'assets/[name][hash][ext][query]' },
      },
    ],
  },
  plugins: [
    new webpack.DefinePlugin({
      __APP_CONFIG__: JSON.stringify(appConfig),
    }),
    new VueLoaderPlugin(),
    new HtmlWebpackPlugin({ template: path.resolve(__dirname, 'index.html') }),
    new CopyWebpackPlugin({ patterns: [{ from: path.resolve(__dirname, 'public'), to: '.' }] }),
  ],
  devServer: {
    host: 'localhost',
    port: 7004,
    historyApiFallback: true,
    hot: true,
    open: false,
    headers: {
      'Access-Control-Allow-Origin': '*',
    },
    static: { directory: path.resolve(__dirname, 'public'), watch: false },
  },
  watchOptions: { poll: 1000, ignored: /node_modules/ },
  devtool: 'source-map',
}
