import { Lock, Zap, Shield, DollarSign, Activity, Globe } from "lucide-react"
import { Card } from "@/components/ui/card"

export function Features() {
  const features = [
    {
      icon: Lock,
      title: "Zero-Knowledge Encryption",
      description: "Your data is encrypted before it leaves your device. Only you hold the keys.",
    },
    {
      icon: Zap,
      title: "Parallel Performance",
      description: "Upload and download at lightning speed with parallel chunking technology.",
    },
    {
      icon: Shield,
      title: "Fault-Tolerant Network",
      description: "Data replicated across multiple nodes ensures 99.99% availability.",
    },
    {
      icon: DollarSign,
      title: "Passive Income",
      description: "Monetize unused disk space easily and earn rewards automatically.",
    },
    {
      icon: Activity,
      title: "Real-Time Dashboard",
      description: "Monitor usage, earnings, and node health with our intuitive dashboard.",
    },
    {
      icon: Globe,
      title: "Global Network",
      description: "Join thousands of nodes worldwide creating a truly decentralized cloud.",
    },
  ]

  return (
    <section id="features" className="py-20 bg-secondary/30">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center mb-16">
          <h2 className="text-4xl font-bold mb-4">Key Features</h2>
          <p className="text-xl text-muted-foreground max-w-2xl mx-auto">
            Enterprise-grade security meets community-driven innovation
          </p>
        </div>

        <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-6 max-w-6xl mx-auto">
          {features.map((feature, index) => (
            <Card key={index} className="p-6 bg-card border-border hover:border-primary/50 transition-all group">
              <div className="p-3 rounded-lg bg-primary/10 w-fit mb-4 group-hover:bg-primary/20 transition-colors">
                <feature.icon className="h-6 w-6 text-primary" />
              </div>
              <h3 className="text-xl font-bold mb-2">{feature.title}</h3>
              <p className="text-muted-foreground leading-relaxed">{feature.description}</p>
            </Card>
          ))}
        </div>
      </div>
    </section>
  )
}
