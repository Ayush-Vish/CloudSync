import { Hero } from "@/components/hero"
import { WhyCloudSync } from "@/components/why-cloudsync"
import { UserPaths } from "@/components/user-paths"
import { HowItWorks } from "@/components/how-it-works"
import { Features } from "@/components/features"
import { AgentDownload } from "@/components/agent-download"
import { Incentives } from "@/components/incentives"
import { TrustSecurity } from "@/components/trust-security"
import { Community } from "@/components/community"
import { Footer } from "@/components/footer"
import { Header } from "@/components/header"

export default function Page() {
  return (
    <div className="min-h-screen">
      <Header />
      <main>
        <Hero />
        <WhyCloudSync />
        <UserPaths />
        <HowItWorks />
        <Features />
        <AgentDownload />
        <Incentives />
        <TrustSecurity />
        <Community />
      </main>
      <Footer />
    </div>
  )
}
