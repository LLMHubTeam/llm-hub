import { createFileRoute, redirect } from '@tanstack/react-router'

import { InvoiceAdmin } from '@/features/invoices/admin'
import {
  ADMIN_PERMISSION_ACTIONS,
  ADMIN_PERMISSION_RESOURCES,
  hasPermission,
} from '@/lib/admin-permissions'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

export const Route = createFileRoute('/_authenticated/invoices/')({
  beforeLoad: () => {
    const { auth } = useAuthStore.getState()
    if (
      !auth.user ||
      auth.user.role < ROLE.ADMIN ||
      !hasPermission(
        auth.user,
        ADMIN_PERMISSION_RESOURCES.INVOICE,
        ADMIN_PERMISSION_ACTIONS.READ
      )
    ) {
      throw redirect({ to: '/403' })
    }
  },
  component: InvoiceAdmin,
})
