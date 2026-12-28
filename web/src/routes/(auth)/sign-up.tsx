/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { createFileRoute, redirect } from '@tanstack/react-router'
import { z } from 'zod'

import { parsePluginLoginContext } from '@/features/auth/lib/plugin-redirect'
import { SignUp } from '@/features/auth/sign-up'
import { useAuthStore } from '@/stores/auth-store'

const searchSchema = z.object({
  redirect_uri: z.string().optional(),
  extension_id: z.string().optional(),
  client: z.string().optional(),
  state: z.string().optional(),
  intent: z.string().optional(),
})

export const Route = createFileRoute('/(auth)/sign-up')({
  component: SignUp,
  validateSearch: searchSchema,
  beforeLoad: async ({ search }) => {
    const pluginCtx = parsePluginLoginContext(search)
    const { auth } = useAuthStore.getState()

    if (auth.user) {
      if (pluginCtx) {
        throw redirect({
          to: '/plugin/connect',
          search: {
            redirect_uri: pluginCtx.redirectUri,
            extension_id: search.extension_id,
            client: pluginCtx.client,
            state: pluginCtx.state,
          },
          replace: true,
        })
      }
      throw redirect({ to: '/dashboard' })
    }
  },
})
