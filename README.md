# 🚀 GopherNet Template

**Build and earn emissions in 5 minutes.** Launch your own GopherNet - a specialized service that competes for GOAI emission rewards on the Gopher blockchain.

## 📚 Table of Contents
- [What Are GopherNets?](#what-are-gophernets)
- [Quick Start](#quick-start)
- [How It Works](#how-it-works)
- [Configuration](#configuration)
- [Examples](#examples)
- [Emissions & Rewards](#emissions--rewards)
- [FAQ](#faq)

---

## What Are GopherNets?

**GopherNets are modular, specialized services within the Gopher ecosystem where both data providers and application developers compete for emission rewards.** 

Think of them as Gopher's subnet innovation - similar to Bittensor subnets, but purpose-built for the entire data economy. Unlike traditional subnets that require separate chains, GopherNets are **off-chain services** that plug directly into the main Gopher chain.

### GopherNets Can Be:

**🔍 Data Infrastructure Networks**
- **TEE Scraper Networks**: Hardware-verified web data collection
- **Social Intelligence**: Real-time social media feeds with sentiment analysis  
- **Financial Data**: Market data feeds, on-chain analytics
- **Research Networks**: Academic papers, patents, scientific datasets

**🛠️ Applications**  
- **GoTrader**: AI-powered trading platform
- **Analytics Dashboards**: Data visualization and insights
- **AI Agents**: Specialized bots using Gopher's verified data
- **Any app** that provides value to users

### Why Build a GopherNet?

✅ **Earn GOAI Emissions** - Get funded through governance based on value provided  
✅ **No Chain to Run** - Just deploy your service and demonstrate value  
✅ **Community-Driven** - Token holders vote on emission allocations  
✅ **Instant Start** - Launch your service and submit a proposal  
✅ **Proven Model** - GoTrader and Bittensor Subnet 42 already validating the approach

### Technical Features

🚀 **Modern Stack**
- Echo v4 framework for high-performance REST APIs
- Go 1.25 with latest optimizations and features
- Context-aware graceful shutdown
- Comprehensive middleware (CORS, logging, recovery, request IDs)

📡 **Rich API**
- RESTful endpoints with JSON responses
- Interactive API documentation at `/docs`
- Prometheus metrics endpoint for monitoring
- Public dashboard for community transparency

🛠️ **Production Ready**
- Proper error handling and logging
- Health checks and status endpoints
- Docker containerization
- Automated testing suite  

---

## 🚀 Quick Start

Get your GopherNet running in 5 minutes:

```bash
# 1. Clone the template
git clone https://github.com/gopher-lab/gophernet-template
cd gophernet-template

# 2. Configure your GopherNet
cp config.yml.example config.yml
# Edit config.yml with your details (name, type, description)

# 3. Launch your service
docker-compose up -d

# 4. Submit a governance proposal for emissions
./create-proposal.sh

# 🎉 That's it! Your GopherNet is now:
# - Running and serving users/data
# - Ready to receive emissions once governance approves
```

### Getting Emissions

```bash
# 1. Create your funding proposal
gopherd tx gov submit-proposal add-emission-destination.json --from <your-wallet>

# 2. Rally community support
# Share your GopherNet's value proposition
# Demonstrate traction and utility

# 3. Once approved, check your allocation
gopherd query emissions destination-stats gophernet_<your-name>
```

---

## 🔧 How It Works

### The Flow

```mermaid
Build Your GopherNet (Off-chain Service)
         ↓
    Launch and demonstrate value
         ↓
Submit Governance Proposal for Emissions
         ↓
    Community evaluates your GopherNet
         ↓
    Governance votes on emission allocation
         ↓
If Approved: Module Account Created
         ↓
    Emissions distributed each block
         ↓
GOAI Flows to Your GopherNet Account
```

### Architecture

1. **Your Service** runs off-chain (Docker, cloud, bare metal - your choice)
2. **Modern API** built with Echo framework for high performance and clean routing
3. **Governance Proposal** requests emission allocation based on value provided
4. **Community Assessment** evaluates your GopherNet's contribution
5. **Emission Distribution** happens automatically once approved

### What the Community Evaluates

**For Data Providers:**
- Volume and quality of data provided
- Verification methods (TEE attestations, proofs)
- Uniqueness and value of data
- Track record and reliability

**For Applications:**
- Real users and adoption metrics
- Revenue generation for the ecosystem
- Innovation and utility provided
- Community benefit and impact

---

## ⚙️ Configuration

### `config.yml` Structure

```yaml
# Your GopherNet Identity
gophernet_name: "my-awesome-gophernet"    # Unique name (lowercase, hyphens)
gophernet_type: "data"                    # "data" or "application"
description: "TEE-verified social data"   # What your GopherNet does

# Operator Details  
operator_address: "gopher1abc..."         # Your Gopher chain address
operator_key_name: "my-key"              # Key name in gopherd keyring

# Service Configuration
service_endpoint: "https://api.my-gophernet.com"  # Your API endpoint
service_port: 8080                                # Local port
metrics_interval: 3600                            # Seconds between submissions

# Chain Connection
chain_rpc: "https://rpc.gopher.ai:26657"         # Gopher mainnet RPC
chain_id: "gopher-mainnet"                       # Chain ID
```

### Environment Variables

```bash
# Optional: Override config via environment
export GOPHERNET_NAME="my-gophernet"
export OPERATOR_KEY="my-wallet"
export CHAIN_RPC="http://localhost:26657"  # For local testing
```

---

## 📊 Examples

### Example 1: Data Provider (TEE Scraper)

**Service Implementation:**
```go
// TEE scraper that collects verified web data
func (gn *GopherNet) CollectAndVerifyData() {
    // Scrape data inside TEE
    data := scrapeWebsites(gn.targets)
    
    // Generate TEE attestation
    proof := tee.GenerateAttestation(data)
    
    // Store and make available via API
    gn.storage.Store(data, proof)
    gn.serveDataAPI(data, proof)
}
```

**Governance Proposal:**
```json
{
  "title": "Fund TEE Scraper Network - Verified Web3 Data",
  "description": "We provide 10M+ verified data rows daily with TEE attestation",
  "messages": [{
    "@type": "/gopher.emissions.v1.MsgAddEmissionDestination",
    "module": "gophernet_tee_scraper",
    "weight": "0.05",
    "description": "TEE-verified data collection network"
  }],
  "supporting_evidence": {
    "dashboard": "https://tee-scraper.gophernet.io",
    "current_metrics": "10M rows/day, 99.9% uptime",
    "tee_verification": "Intel SGX attestation enabled",
    "clients": "5 major DeFi protocols using our data"
  }
}
```

### Example 2: Application (Trading Platform)

**Service Implementation:**
```go
// AI-powered trading platform
func (gn *GopherNet) RunTradingPlatform() {
    // Serve user requests
    gn.handleAPIRequests()
    gn.executeTradeStrategies()
    
    // Track and report value created
    gn.trackUserMetrics()
    gn.calculateRevenueShare()
}
```

**Governance Proposal:**
```json
{
  "title": "Fund GoTrader - AI Trading Platform",
  "description": "GoTrader serves 5,000+ active traders, generating 100K GOAI monthly revenue",
  "messages": [{
    "@type": "/gopher.emissions.v1.MsgAddEmissionDestination",
    "module": "gophernet_gotrader",
    "weight": "0.10",
    "description": "AI-powered trading platform"
  }],
  "supporting_evidence": {
    "dashboard": "https://gotrader.gophernet.io",
    "users": "5,420 active traders",
    "revenue": "100,000 GOAI/month",
    "revenue_share": "20% goes back to GOAI holders"
  }
}
```

---

## 💰 Emissions & Rewards

### How Emissions Work

1. **Submit Proposal** - Request emission allocation via governance
2. **Community Votes** - Token holders evaluate your GopherNet's value
3. **Allocation Set** - If approved, you receive a % of total emissions
4. **Automatic Distribution** - GOAI flows to your account every block

### Example Governance Proposal

```json
{
  "title": "Add GoTrader to Emission Recipients",
  "description": "GoTrader provides AI-powered trading generating $1M ARR",
  "messages": [{
    "@type": "/gopher.emissions.v1.MsgAddEmissionDestination",
    "authority": "gopher1gov...",
    "module": "gophernet_gotrader",
    "weight": "0.10",
    "description": "AI trading platform GopherNet"
  }]
}
```

### Example Emission Distribution

```
Total Daily Emissions: 565,513 GOAI

Current Distribution (after governance approval):
- Staking Rewards: 50% (282,756 GOAI)
- Community Pool: 20% (113,102 GOAI)
- GoTrader: 15% (84,827 GOAI)
- TEE Scraper Net: 10% (56,551 GOAI)
- Your GopherNet: 5% (28,275 GOAI)
```

### Maximizing Your Allocation

📊 **Demonstrate Value**
- Show real usage metrics and adoption
- Provide transparent reporting
- Share revenue/impact numbers

🤝 **Engage Community**  
- Regular updates on progress
- Respond to community feedback
- Collaborate with other GopherNets

🎯 **Deliver Results**
- Meet or exceed promised milestones
- Maintain high quality service
- Contribute to ecosystem growth

---

## 🛠️ Advanced Features

### Community Engagement Dashboard

Build a compelling public dashboard to showcase your value:

```go
// Add real-time metrics to your dashboard
func (gn *GopherNet) GetPublicMetrics() map[string]interface{} {
    return map[string]interface{}{
        "total_value_created": gn.calculateValueMetrics(),
        "ecosystem_impact": gn.getEcosystemImpact(),
        "user_testimonials": gn.getUserFeedback(),
        "revenue_shared": gn.getRevenueSharing(),
    }
}
```

### Governance Participation

Actively participate to build community trust:

```bash
# Vote on other proposals
gopherd tx gov vote <proposal-id> yes --from operator

# Delegate to validators who support GopherNets
gopherd tx staking delegate <validator> 1000ugoai --from operator
```

### Performance Reporting

Create regular reports for the community:

```markdown
## Monthly GopherNet Report

### Key Metrics
- Users Served: 10,000+
- Data Processed: 50M records
- Revenue Generated: 100,000 GOAI
- Uptime: 99.9%

### Milestones Achieved
- ✅ Launched TEE verification
- ✅ Integrated with 5 data sources
- ✅ Open-sourced client libraries

### Next Month Goals
- Launch mobile app
- Add 3 new data sources
- Reach 15,000 users
```

---

## ❓ FAQ

**Q: Do I need to run a blockchain?**  
A: No! GopherNets are off-chain services. You just run your application/data service.

**Q: How do I get emissions?**  
A: Submit a governance proposal requesting an allocation. The community votes based on your GopherNet's value.

**Q: How often are emissions distributed?**  
A: Every block (~6 seconds), automatically sent to approved GopherNets.

**Q: Can I update my emission allocation?**  
A: Yes, submit a new governance proposal to request a weight adjustment.

**Q: What if my service goes down?**  
A: Your emissions continue (they're governance-controlled), but the community may vote to reduce/remove allocation if you're not providing value.

**Q: How does the community evaluate GopherNets?**  
A: Based on demonstrated value: real users, data quality, revenue generation, ecosystem contribution.

**Q: Can I run multiple GopherNets?**  
A: Yes, but each needs its own governance proposal and module account.

**Q: What metrics should I share?**  
A: Any metrics that demonstrate value: users, data volume, revenue, uptime, etc. Use the public dashboard!

---

## 📖 Resources

- **Documentation**: [docs.gopher.ai/gophernets](https://docs.gopher.ai/gophernets)
- **Discord**: [discord.gg/gopher](https://discord.gg/gopher)
- **Example GopherNets**: [github.com/gopher-lab/gophernet-examples](https://github.com/gopher-lab/gophernet-examples)
- **Main Chain Explorer**: [explorer.gopher.ai](https://explorer.gopher.ai)

---

## 🤝 Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

---

**Ready to build?** Start with the [Quick Start](#quick-start) and join the future of the data economy! 🚀