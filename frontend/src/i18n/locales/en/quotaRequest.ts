// fork: quota requests / quota approval
export default {
  nav: 'Quota Request',
  adminNav: 'Quota Approval',
  title: 'Quota Request',
  description: 'Request additional balance from the platform',

  overview: {
    currentBalance: 'Current Balance',
    remainingFree: 'Instant grants left this week',
    freeMax: 'Instant grant limit',
    balanceLimit: 'Not available while your balance is above ${limit}',
    nextReset: 'Next reset',
    resetRule: 'Resets to {count} every Monday 00:00'
  },

  form: {
    title: 'Request Quota',
    amount: 'Amount ($)',
    amountPlaceholder: 'Amount to add',
    quickAmounts: 'Quick amounts',
    reason: 'Reason',
    reasonPlaceholder: 'Explain what you need the extra quota for, so an admin can review it',
    autoHint: 'Eligible for an instant grant: the balance is added right away and uses 1 instant grant.',
    manualNoQuota: 'No instant grants left this week. Add a reason to submit it for admin approval.',
    manualOverLimit: 'Amount exceeds the instant grant limit of ${max}. Add a reason to submit it for admin approval (does not use an instant grant).',
    manualBalanceOverLimit: 'Your balance is above ${limit}, so instant grants are unavailable. Add a reason to submit it for admin approval (does not use an instant grant).',
    pendingBlocked: 'You already have a request awaiting approval. Wait for the result or withdraw it first.',
    submitAuto: 'Add Now',
    submitManual: 'Submit for Approval',
    submitting: 'Submitting…',
    autoGranted: '${amount} added to your balance',
    submitted: 'Request submitted, waiting for admin approval'
  },

  pending: {
    title: 'Pending Request',
    amount: 'Amount',
    reason: 'Reason',
    submittedAt: 'Submitted',
    cancel: 'Withdraw',
    cancelTitle: 'Withdraw Request',
    cancelConfirm: 'Withdraw this pending quota request?',
    cancelled: 'Request withdrawn'
  },

  history: {
    title: 'Request History',
    empty: 'No requests yet',
    loadFailed: 'Failed to load request history',
    granted: 'Granted',
    reviewNote: 'Admin note'
  },

  kind: {
    auto: 'Instant',
    manual: 'Approval'
  },

  status: {
    approved: 'Approved',
    pending: 'Pending',
    rejected: 'Rejected',
    cancelled: 'Withdrawn'
  },

  errors: {
    QUOTA_REQUEST_INVALID_AMOUNT: 'Invalid amount. Enter at least 0.01',
    QUOTA_REQUEST_REASON_REQUIRED: 'A reason is required for requests that need approval',
    QUOTA_REQUEST_REASON_TOO_LONG: 'Reason is too long (max 1000 characters)',
    QUOTA_REQUEST_PENDING_EXISTS: 'You already have a pending request',
    QUOTA_REQUEST_NOT_FOUND: 'Request not found',
    QUOTA_REQUEST_NOT_PENDING: 'This request has already been handled. Please refresh',
    QUOTA_REQUEST_ADMIN_NOT_ALLOWED: 'Admin accounts cannot submit quota requests',
    QUOTA_REQUEST_REJECT_NOTE_REQUIRED: 'A reason is required when rejecting',
    QUOTA_REQUEST_NOTE_TOO_LONG: 'Note is too long (max 1000 characters)',
    QUOTA_REQUEST_INVALID_SETTINGS: 'Setting values are out of range'
  },

  admin: {
    title: 'Quota Approval',
    description: 'Review and approve user quota requests',
    viewList: 'List',
    viewCalendar: 'Calendar',
    searchPlaceholder: 'Search email / username / ID',
    allKinds: 'All types',
    allStatuses: 'All statuses',
    pendingCount: '{count} pending',
    onlyPending: 'Pending only',
    clearDate: 'Clear date',
    loadFailed: 'Failed to load',
    columns: {
      id: 'ID',
      user: 'User',
      kind: 'Type',
      requested: 'Requested',
      granted: 'Granted',
      status: 'Status',
      reason: 'Reason / Note',
      createdAt: 'Submitted',
      reviewedAt: 'Review',
      actions: 'Actions'
    },
    approve: 'Approve',
    reject: 'Reject',
    approveTitle: 'Approve Quota Request',
    rejectTitle: 'Reject Quota Request',
    applicant: 'Applicant',
    requestedAmount: 'Requested amount',
    reason: 'Reason',
    grantAmount: 'Amount to grant ($)',
    grantAmountHint: 'You can grant a different amount than requested',
    note: 'Note (optional, visible to the user)',
    rejectNote: 'Rejection reason (required, visible to the user)',
    approved: 'Approved and balance granted',
    rejected: 'Rejected',
    reviewer: 'Reviewer',
    settings: {
      button: 'Rules',
      title: 'Quota Request Rules',
      weeklyFreeCount: 'Instant grants per week',
      weeklyFreeCountHint: 'Resets every Monday 00:00 (system timezone). 0 means every request needs approval',
      freeMaxAmount: 'Instant grant limit ($)',
      freeMaxAmountHint: 'Requests up to this amount are granted instantly while grants remain',
      freeBalanceLimit: 'Instant grant balance cap ($)',
      freeBalanceLimitHint: 'Users whose current balance is above this cannot use instant grants and must submit for approval',
      saved: 'Rules saved'
    },
    calendar: {
      today: 'Today',
      prevMonth: 'Previous month',
      nextMonth: 'Next month',
      weekdays: 'Mon,Tue,Wed,Thu,Fri,Sat,Sun',
      auto: 'Instant',
      pending: 'Pending',
      approved: 'Approved',
      rejected: 'Rejected',
      cancelled: 'Withdrawn',
      monthTotal: 'This month: {auto} instant (${autoAmount}), {approved} approved (${approvedAmount}), {pending} pending',
      clickHint: 'Click a date to see that day\'s requests'
    }
  }
}
