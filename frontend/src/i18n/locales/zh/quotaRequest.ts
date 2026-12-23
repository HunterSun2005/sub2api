// fork: 额度申请 / 额度审批
export default {
  nav: '额度申请',
  adminNav: '额度审批',
  title: '额度申请',
  description: '向平台申请增加账户余额',

  overview: {
    currentBalance: '当前余额',
    remainingFree: '本周剩余免审批次数',
    freeMax: '单次免审批上限',
    balanceLimit: '余额超过 ${limit} 时不可免审批',
    nextReset: '下次重置',
    resetRule: '每周一 00:00 重置为 {count} 次'
  },

  form: {
    title: '申请额度',
    amount: '申请金额（$）',
    amountPlaceholder: '输入要增加的金额',
    quickAmounts: '快捷金额',
    reason: '申请理由',
    reasonPlaceholder: '请说明用途和需要更多额度的原因，便于管理员审核',
    autoHint: '符合免审批条件，提交后立即到账，并消耗 1 次免审批次数。',
    manualNoQuota: '本周免审批次数已用完，需要填写理由提交管理员审批。',
    manualOverLimit: '金额超过单次免审批上限 ${max}，需要填写理由提交管理员审批（不消耗免审批次数）。',
    manualBalanceOverLimit: '当前余额超过 ${limit}，不可使用免审批次数，需要填写理由提交管理员审批（不消耗免审批次数）。',
    pendingBlocked: '你已有一条待审批申请，请等待审批结果或撤回后再提交。',
    submitAuto: '立即到账',
    submitManual: '提交审批',
    submitting: '提交中…',
    autoGranted: '已到账 ${amount}',
    submitted: '申请已提交，请等待管理员审批'
  },

  pending: {
    title: '待审批的申请',
    amount: '申请金额',
    reason: '理由',
    submittedAt: '提交时间',
    cancel: '撤回申请',
    cancelTitle: '撤回申请',
    cancelConfirm: '确定撤回这条待审批的额度申请吗？',
    cancelled: '申请已撤回'
  },

  history: {
    title: '申请记录',
    empty: '还没有申请记录',
    loadFailed: '加载申请记录失败',
    granted: '到账',
    reviewNote: '管理员备注'
  },

  kind: {
    auto: '免审批',
    manual: '人工审批'
  },

  status: {
    approved: '已通过',
    pending: '待审批',
    rejected: '已驳回',
    cancelled: '已撤回'
  },

  errors: {
    QUOTA_REQUEST_INVALID_AMOUNT: '金额无效，请输入 0.01 以上的金额',
    QUOTA_REQUEST_REASON_REQUIRED: '需要审批的申请必须填写理由',
    QUOTA_REQUEST_REASON_TOO_LONG: '理由过长，最多 1000 字',
    QUOTA_REQUEST_PENDING_EXISTS: '你已有一条待审批申请',
    QUOTA_REQUEST_NOT_FOUND: '申请不存在',
    QUOTA_REQUEST_NOT_PENDING: '该申请已被处理，请刷新',
    QUOTA_REQUEST_ADMIN_NOT_ALLOWED: '管理员账户不能提交额度申请',
    QUOTA_REQUEST_REJECT_NOTE_REQUIRED: '驳回时必须填写原因',
    QUOTA_REQUEST_NOTE_TOO_LONG: '备注过长，最多 1000 字',
    QUOTA_REQUEST_INVALID_SETTINGS: '设置值超出允许范围'
  },

  admin: {
    title: '额度审批',
    description: '查看并审批用户的额度申请',
    viewList: '列表',
    viewCalendar: '日历',
    searchPlaceholder: '搜索用户邮箱 / 用户名 / ID',
    allKinds: '全部类型',
    allStatuses: '全部状态',
    pendingCount: '{count} 条待审批',
    onlyPending: '只看待审批',
    clearDate: '清除日期',
    loadFailed: '加载失败',
    columns: {
      id: 'ID',
      user: '用户',
      kind: '类型',
      requested: '申请金额',
      granted: '发放金额',
      status: '状态',
      reason: '理由 / 备注',
      createdAt: '提交时间',
      reviewedAt: '审批',
      actions: '操作'
    },
    approve: '通过',
    reject: '驳回',
    approveTitle: '通过额度申请',
    rejectTitle: '驳回额度申请',
    applicant: '申请人',
    requestedAmount: '申请金额',
    reason: '申请理由',
    grantAmount: '发放金额（$）',
    grantAmountHint: '可修改为与申请不同的金额',
    note: '备注（可选，用户可见）',
    rejectNote: '驳回原因（必填，用户可见）',
    approved: '已通过，余额已发放',
    rejected: '已驳回',
    reviewer: '审批人',
    settings: {
      button: '规则设置',
      title: '额度申请规则',
      weeklyFreeCount: '每周免审批次数',
      weeklyFreeCountHint: '每周一 00:00（系统时区）重置，0 表示所有申请都需审批',
      freeMaxAmount: '单次免审批上限（$）',
      freeMaxAmountHint: '不超过此金额且有剩余次数时免审批直接到账',
      freeBalanceLimit: '免审批余额上限（$）',
      freeBalanceLimitHint: '用户当前余额超过此值时不可使用免审批次数，只能提交人工审批',
      saved: '规则已保存'
    },
    calendar: {
      today: '今天',
      prevMonth: '上个月',
      nextMonth: '下个月',
      weekdays: '一,二,三,四,五,六,日',
      auto: '免审批',
      pending: '待审批',
      approved: '已通过',
      rejected: '已驳回',
      cancelled: '已撤回',
      monthTotal: '本月：免审批 {auto} 笔 ${autoAmount}，人工通过 {approved} 笔 ${approvedAmount}，待审批 {pending} 笔',
      clickHint: '点击日期查看当天的申请列表'
    }
  }
}
