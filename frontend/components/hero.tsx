import { Button } from "@/components/ui/button"
import { Download, LayoutDashboard } from "lucide-react"
import Link from "next/link"
import { NetworkVisualization } from "@/components/network-visualization"

export function Hero() {
  return (
    <section className="relative min-h-screen flex items-center justify-center overflow-hidden pt-16">
      <NetworkVisualization />

      <div className="container relative z-10 mx-auto px-4 sm:px-6 lg:px-8 py-20">
        <div className="max-w-4xl mx-auto text-center">
          <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-primary/10 border border-primary/20 mb-8">
            <span className="relative flex h-2 w-2">
              <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-primary opacity-75"></span>
              <span className="relative inline-flex rounded-full h-2 w-2 bg-primary"></span>
            </span>
            <span className="text-sm text-primary font-medium">Decentralized Storage Network</span>
          </div>

          <h1 className="text-5xl sm:text-6xl lg:text-7xl font-bold mb-6 text-balance leading-tight">
            Decentralize the Cloud. <span className="text-primary">Own and Monetize</span> Your Storage.
          </h1>

          <p className="text-xl text-muted-foreground mb-10 max-w-2xl mx-auto text-pretty leading-relaxed">
            Store your data securely or turn unused disk space into passive income — all powered by a global distributed
            storage network.
          </p>

          <div className="flex flex-col sm:flex-row items-center justify-center gap-4">
            <Button size="lg" className="gap-2 text-base" asChild>
              <Link href="https://github.com/Ayush-Vish/CloudSync/blob/main/bin/cloudsync-agent" target="_blank">
                <Download className="h-5 w-5" />
                Download CloudSync Agent
              </Link>
            </Button>
            <Button size="lg" variant="outline" className="gap-2 text-base bg-transparent" asChild>
              <Link href="#dashboard">
                <LayoutDashboard className="h-5 w-5" />
                Explore the Dashboard
              </Link>
            </Button>
          </div>
        </div>
      </div>
    </section>
  )
}
