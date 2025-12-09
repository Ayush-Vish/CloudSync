import { Card } from "@/components/ui/card"
import { DollarSign, TrendingUp } from "lucide-react"

export function Incentives() {
  return (
    <section className="py-20 bg-secondary/30">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="max-w-4xl mx-auto">
          <div className="text-center mb-12">
            <h2 className="text-4xl font-bold mb-4">Incentive & Reward System</h2>
            <p className="text-xl text-muted-foreground">
              Earn storage credits or tokens by contributing to the network
            </p>
          </div>

          <div className="grid md:grid-cols-2 gap-6">
            <Card className="p-8 bg-card border-border">
              <div className="flex items-center gap-3 mb-4">
                <div className="p-3 rounded-lg bg-primary/10">
                  <DollarSign className="h-6 w-6 text-primary" />
                </div>
                <h3 className="text-2xl font-bold">Earn Rewards</h3>
              </div>
              <p className="text-muted-foreground leading-relaxed mb-4">
                Get compensated for every GB of storage you provide to the network. Payments are automatic and
                transparent.
              </p>
              <div className="p-4 rounded-lg bg-primary/5 border border-primary/20">
                <p className="text-sm text-muted-foreground mb-1">Example</p>
                <p className="text-lg font-bold text-foreground">Lend 500 GB → Earn up to $15/month</p>
              </div>
            </Card>

            <Card className="p-8 bg-card border-border">
              <div className="flex items-center gap-3 mb-4">
                <div className="p-3 rounded-lg bg-accent/10">
                  <TrendingUp className="h-6 w-6 text-accent" />
                </div>
                <h3 className="text-2xl font-bold">Storage Credits</h3>
              </div>
              <p className="text-muted-foreground leading-relaxed mb-4">
                Use earned credits to store your own data on the network. The more you contribute, the more you can
                store.
              </p>
              <div className="p-4 rounded-lg bg-accent/5 border border-accent/20">
                <p className="text-sm text-muted-foreground mb-1">Benefit</p>
                <p className="text-lg font-bold text-foreground">1 GB shared = 2 GB storage credit</p>
              </div>
            </Card>
          </div>
        </div>
      </div>
    </section>
  )
}
