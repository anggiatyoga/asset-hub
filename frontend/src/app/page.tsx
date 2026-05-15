import { redirect } from 'next/navigation'
import { cookies } from 'next/headers'

export default function Home() {
  const token = cookies().get('access_token')?.value
  redirect(token ? '/dashboard' : '/login')
}
