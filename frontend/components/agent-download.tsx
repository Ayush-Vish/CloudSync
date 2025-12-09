import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Download, Terminal } from "lucide-react"
import Link from "next/link"

export function AgentDownload() {
  return (
    <section id="download" className="py-20 border-t border-border/40">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="max-w-4xl mx-auto">
          <div className="text-center mb-12">
            <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-accent/10 border border-accent/20 mb-6">
              <Download className="h-4 w-4 text-accent" />
              <span className="text-sm text-accent font-medium">Start Earning in 5 Minutes</span>
            </div>
            <h2 className="text-4xl font-bold mb-4">Download CloudSync Agent</h2>
            <p className="text-xl text-muted-foreground">
              Get started with our easy-to-use agent and join the decentralized storage revolution
            </p>
          </div>

          <Card className="p-8 bg-card border-border">
            <div className="space-y-6">
              <div>
                <div className="flex items-center gap-2 mb-3">
                  <div className="w-8 h-8 rounded-full bg-primary/10 flex items-center justify-center text-sm font-bold text-primary">
                    1
                  </div>
                  <h3 className="text-lg font-bold">Download the Agent Binary</h3>
                </div>
                <div className="ml-10">
                  <Button className="gap-2" asChild>
                    <Link href="https://github.com/Ayush-Vish/CloudSync/blob/main/bin/cloudsync-agent" target="_blank">
                      <Download className="h-4 w-4" />
                      Download Agent
                    </Link>
                  </Button>
                </div>
              </div>

              <div>
                <div className="flex items-center gap-2 mb-3">
                  <div className="w-8 h-8 rounded-full bg-primary/10 flex items-center justify-center text-sm font-bold text-primary">
                    2
                  </div>
                  <h3 className="text-lg font-bold">Register with the Network</h3>
                </div>
                <div className="ml-10">
                  <div className="bg-secondary/50 rounded-lg p-4 font-mono text-sm border border-border">
                    <div className="flex items-center gap-2 text-muted-foreground mb-2">
                      <Terminal className="h-4 w-4" />
                      <span>Terminal</span>
                    </div>
                    <code className="text-foreground">./cloudsync-agent register --email your@email.com</code>
                  </div>
                </div>
              </div>

              <div>
                <div className="flex items-center gap-2 mb-3">
                  <div className="w-8 h-8 rounded-full bg-primary/10 flex items-center justify-center text-sm font-bold text-primary">
                    3
                  </div>
                  <h3 className="text-lg font-bold">Start Offering Storage</h3>
                </div>
                <div className="ml-10">
                  <div className="bg-secondary/50 rounded-lg p-4 font-mono text-sm border border-border">
                    <div className="flex items-center gap-2 text-muted-foreground mb-2">
                      <Terminal className="h-4 w-4" />
                      <span>Terminal</span>
                    </div>
                    <code className="text-foreground">./cloudsync-agent start --storage 500GB</code>
                  </div>
                </div>
              </div>

              <div className="pt-4 border-t border-border">
                <p className="text-sm text-muted-foreground text-center">
                  Need help? Check out our{" "}
                  <Link
                    href="https://github.com/Ayush-Vish/CloudSync"
                    className="text-primary hover:underline"
                    target="_blank"
                  >
                    documentation
                  </Link>{" "}
                  or join our community
                </p>
              </div>
            </div>
          </Card>
        </div>
      </div>
    </section>
  )
}
