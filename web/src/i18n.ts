export type Lang = 'zh-CN' | 'en-US';

export const messages = {
  'zh-CN': {
    brandSub: 'Claude 隔离环境魔盒',
    nav: {
      overview: '总览仪表盘',
      boxes: '环境魔盒',
      nodes: '节点与代理',
      ssh: 'SSH 服务器',
      regions: '地区系统预设',
      policy: '出口与防泄露',
      settings: '系统设置',
    },
    quick: {
      newBox: '新建魔盒',
      importNode: '导入节点',
      addSSH: '添加服务器',
      localAudit: '本机出口自检',
      refresh: '刷新',
    },
    disclaimer: '网络与指纹检测仅展示当前采样证据，助力隐私隔离与环境一致化，无法保证账户免受平台限制。',
  },
  'en-US': {
    brandSub: 'Isolated Claude VM Box',
    nav: {
      overview: 'Overview',
      boxes: 'VM Boxes',
      nodes: 'Proxy Nodes',
      ssh: 'SSH Servers',
      regions: 'Region Presets',
      policy: 'Exit & NetGuard',
      settings: 'Settings',
    },
    quick: {
      newBox: 'New Box',
      importNode: 'Import Nodes',
      addSSH: 'Add SSH Host',
      localAudit: 'Local Audit',
      refresh: 'Refresh',
    },
    disclaimer: 'Checks show sampled configuration and network evidence for isolation & consistency; they do not guarantee platform immunity.',
  },
} as const;
