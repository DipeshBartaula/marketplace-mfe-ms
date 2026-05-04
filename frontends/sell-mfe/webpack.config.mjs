import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { createRequire } from 'node:module'
import HtmlWebpackPlugin from 'html-webpack-plugin'
import CopyWebpackPlugin from 'copy-webpack-plugin'
import { VueLoaderPlugin } from 'vue-loader'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const require = createRequire(import.meta.url)
const packageName = require('./package.json').name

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
        use: [{ loader: 'ts-loader', options: { appendTsSuffixTo: [/\.vue$/], transpileOnly: true } }],
      },
      {
        test: /\.css$/,
        oneOf: [
          {
            resourceQuery: /\?vue/,
            use: ['style-loader', 'css-loader', 'postcss-loader'],
          },
          {
            use: ['style-loader', 'css-loader', 'postcss-loader'],
          },
        ],
      },
      {
        test: /\.(png|jpe?g|gif|svg|ico|webp)$/i,
        type: 'asset/resource',
        generator: { filename: 'assets/[name][hash][ext][query]' },
      },
    ],
  },
  plugins: [
    new VueLoaderPlugin(),
    new HtmlWebpackPlugin({ template: path.resolve(__dirname, 'index.html') }),
    new CopyWebpackPlugin({ patterns: [{ from: path.resolve(__dirname, 'public'), to: '.' }] }),
  ],
  devServer: {
    host: 'localhost',
    port: 7002,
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
