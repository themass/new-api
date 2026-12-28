/*
Copyright (C) 2023-2026 QuantumNous
*/
import { createFileRoute, redirect } from '@tanstack/react-router'
import { z } from 'zod'

const searchSchema = z.object({
  redirect_uri: z.string().optional(),
  extension_id: z.string().optional(),
  client: z.string().optional(),
  state: z.string().optional(),
  intent: z.string().optional(),
  redirect: z.string().optional(),
})

/** Alias for extension docs: /login?redirect_uri=chrome-extension://... */
export const Route = createFileRoute('/(auth)/login')({
  validateSearch: searchSchema,
  beforeLoad: ({ search }) => {
    const hasPlugin =
      search.client === 'naviforge-extension' &&
      Boolean(search.redirect_uri || search.extension_id)
    throw redirect({
      to: hasPlugin ? '/plugin/connect' : '/sign-in',
      search: {
        redirect: search.redirect,
        redirect_uri: search.redirect_uri,
        extension_id: search.extension_id,
        client: search.client,
        state: search.state,
        intent: search.intent,
      },
      replace: true,
    })
  },
})
