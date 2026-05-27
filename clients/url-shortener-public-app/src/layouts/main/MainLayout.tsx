import type { PropsWithChildren } from "react"
import MainLayoutFooter from "./MainLayoutFooter"
import MainLayoutHeader from "./MainLayoutHeader"

export default function MainLayout({ children }: PropsWithChildren) {
  return (
    <div className="min-h-screen bg-slate-50 text-slate-900 pb-20">
      <MainLayoutHeader />
      <main className="max-w-4xl mx-auto px-6 pt-12 md:pt-20">
        {children}
      </main>
      <MainLayoutFooter />
    </div>
  )
}