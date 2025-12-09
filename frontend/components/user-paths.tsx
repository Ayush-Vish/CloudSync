import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { FolderLock, HardDrive, Zap, Shield, DollarSign, Globe } from "lucide-react"
import Link from "next/link"

export function UserPaths() {
  return (
    <section className="py-20 bg-secondary/30">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center mb-16">
          <h2 className="text-4xl font-bold mb-4">Choose Your Path</h2>
          <p className="text-xl text-muted-foreground max-w-2xl mx-auto">
            Whether you need secure storage or want to earn passive income, CloudSync has you covered.
          </p>
        </div>

        <div className="grid md:grid-cols-2 gap-8 max-w-6xl mx-auto">
          <Card className="p-8 bg-card border-border hover:border-primary/50 transition-all">
            <div className="flex items-center gap-3 mb-6">
              <div className="p-3 rounded-lg bg-primary/10">
                <FolderLock className="h-6 w-6 text-primary" />
              </div>
              <h3 className="text-2xl font-bold">For Users</h3>
            </div>

            <ul className="space-y-4 mb-8">
              <li className="flex items-start gap-3">
                <Shield className="h-5 w-5 text-accent mt-0.5 flex-shrink-0" />
                <span className="text-muted-foreground leading-relaxed">
                  Securely store encrypted files across a global network
                </span>
              </li>
              <li className="flex items-start gap-3">
                <Zap className="h-5 w-5 text-accent mt-0.5 flex-shrink-0" />
                <span className="text-muted-foreground leading-relaxed">
                  Fast upload/download using parallel chunking
                </span>
              </li>
              <li className="flex items-start gap-3">
                <Globe className="h-5 w-5 text-accent mt-0.5 flex-shrink-0" />
                <span className="text-muted-foreground leading-relaxed">
                  Always available — even if some nodes fail
                </span>
              </li>
            </ul>

            <Button className="w-full" asChild>
              <Link href="#download">Start Storing</Link>
            </Button>
          </Card>

          <Card className="p-8 bg-card border-border hover:border-accent/50 transition-all">
            <div className="flex items-center gap-3 mb-6">
              <div className="p-3 rounded-lg bg-accent/10">
                <HardDrive className="h-6 w-6 text-accent" />
              </div>
              <h3 className="text-2xl font-bold">For Providers</h3>
            </div>

            <ul className="space-y-4 mb-8">
              <li className="flex items-start gap-3">
                <DollarSign className="h-5 w-5 text-primary mt-0.5 flex-shrink-0" />
                <span className="text-muted-foreground leading-relaxed">Lend unused disk space with one click</span>
              </li>
              <li className="flex items-start gap-3">
                <Zap className="h-5 w-5 text-primary mt-0.5 flex-shrink-0" />
                <span className="text-muted-foreground leading-relaxed">Earn credits or tokens automatically</span>
              </li>
              <li className="flex items-start gap-3">
                <Globe className="h-5 w-5 text-primary mt-0.5 flex-shrink-0" />
                <span className="text-muted-foreground leading-relaxed">Contribute to a decentralized future</span>
              </li>
              <li className="flex items-start gap-3">
                <Shield className="h-5 w-5 text-primary mt-0.5 flex-shrink-0" />
                <span className="text-muted-foreground leading-relaxed">
                  Easy setup — just download and run the agent
                </span>
              </li>
            </ul>

            <Button className="w-full bg-transparent" variant="outline" asChild>
              <Link href="#download">Start Earning</Link>
            </Button>
          </Card>
        </div>
      </div>
    </section>
  )
}
