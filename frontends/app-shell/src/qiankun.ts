import { registerMicroApps, start } from 'qiankun'

let qiankunRegistered = false
let qiankunStarted = false

function registerApps() {
  registerMicroApps([
    {
      name: 'listings-mfe',
      entry: 'http://localhost:7001',
      container: '#subapp-viewport',
      activeRule: '/listings',
      props: {
        basePath: '/listings',
      },
    },
    {
      name: 'sell-mfe',
      entry: 'http://localhost:7002',
      container: '#subapp-viewport',
      activeRule: '/sell',
      props: {
        basePath: '/sell',
      },
    },
    {
      name: 'account-mfe',
      entry: 'http://localhost:7004',
      container: '#subapp-viewport',
      activeRule: '/account',
      props: {
        basePath: '/account',
      },
    },
  ])
}

export function ensureQiankunStarted() {
  if (!qiankunRegistered) {
    registerApps()
    qiankunRegistered = true
  }

  if (!qiankunStarted) {
    start({
      prefetch: false,
      sandbox: true,
    })
    qiankunStarted = true
  }
}
