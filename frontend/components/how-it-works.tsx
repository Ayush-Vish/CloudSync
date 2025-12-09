import { Download, UserPlus, Lock, Coins } from "lucide-react"

export function HowItWorks() {
  const steps = [
    {
      icon: Download,
      title: "Download & Run",
      description: "Download the CloudSync Agent and run it on your machine.",
    },
    {
      icon: UserPlus,
      title: "Register Your Node",
      description: "Register your node with the master server in seconds.",
    },
    {
      icon: Lock,
      title: "Files Distributed",
      description: "Files are split, encrypted, and distributed across the network.",
    },
    {
      icon: Coins,
      title: "Get Rewarded",
      description: "Earn as others use your storage or access your data anytime.",
    },
  ]

  return (
    <section id="how-it-works" className="py-20 border-t border-border/40">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center mb-16">
          <h2 className="text-4xl font-bold mb-4">How It Works</h2>
          <p className="text-xl text-muted-foreground max-w-2xl mx-auto">
            Get started with CloudSync in four simple steps
          </p>
        </div>

        <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-8 max-w-6xl mx-auto">
          {steps.map((step, index) => (
            <div key={index} className="relative">
              <div className="flex flex-col items-center text-center">
                <div className="relative mb-6">
                  <div className="absolute inset-0 bg-primary/20 blur-xl rounded-full"></div>
                  <div className="relative p-4 rounded-full bg-primary/10 border border-primary/20">
                    <step.icon className="h-8 w-8 text-primary" />
                  </div>
                  <div className="absolute -top-2 -right-2 w-8 h-8 rounded-full bg-primary text-primary-foreground flex items-center justify-center text-sm font-bold">
                    {index + 1}
                  </div>
                </div>
                <h3 className="text-xl font-bold mb-2">{step.title}</h3>
                <p className="text-muted-foreground leading-relaxed">{step.description}</p>
              </div>
              {index < steps.length - 1 && (
                <div className="hidden lg:block absolute top-12 left-[60%] w-[80%] h-0.5 bg-gradient-to-r from-primary/50 to-transparent"></div>
              )}
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
