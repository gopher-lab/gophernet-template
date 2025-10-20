# 🚀 GopherNet Quick Start

**Get your GopherNet running in 5 minutes!**

## Prerequisites

- Go 1.25+ (latest stable version 1.25.3)
- Docker & Docker Compose installed
- A Gopher chain wallet with some GOAI for governance proposals
- A clear value proposition for your GopherNet

## Step 1: Clone & Configure

```bash
# Clone the template
git clone https://github.com/gopher-lab/gophernet-template my-gophernet
cd my-gophernet

# Copy and edit configuration
cp config.yml.example config.yml
```

Edit `config.yml` with your details:
- `gophernet_name`: Choose a unique name (e.g., "social-scraper", "defi-trader")
- `gophernet_type`: Either "data" (data provider) or "application" (user-facing app)
- `operator_address`: Your Gopher chain address (will receive emissions)
- `description`: Clear description of what value your GopherNet provides

## Step 2: Initialize

```bash
# Run the initialization script
./init.sh
```

This will:
- ✅ Validate your configuration
- ✅ Create governance proposal templates
- ✅ Set up your service structure
- ✅ Generate a public dashboard

## Step 3: Launch

```bash
# Start with Docker Compose
docker-compose up -d

# Or build and run directly
go build -o gophernet-operator operator.go
./gophernet-operator
```

## Step 4: Verify

```bash
# Check if your service is running
curl http://localhost:8080/health

# View your public dashboard
open http://localhost:8080/dashboard

# Check logs
docker-compose logs -f gophernet-operator
```

## Step 5: Get Emissions

### Prepare Your Proposal

1. **Update the proposal JSON** (`add-emission-proposal.json`):
   - Set your requested weight (start small, e.g., 0.01 = 1%)
   - Add detailed description of value provided

2. **Create supporting documentation**:
   - Metrics demonstrating traction
   - Technical architecture
   - Revenue/value projections
   - Team information

3. **Upload to IPFS** and update the metadata field in proposal

### Submit to Governance

```bash
# Submit your funding proposal
./create-proposal.sh

# Note the proposal ID from the transaction

# Vote on your own proposal
gopherd tx gov vote <proposal-id> yes --from operator
```

### Rally Community Support

- Share your dashboard URL in Discord/Twitter
- Present your metrics and value proposition
- Engage with community questions
- Show consistent performance

## 🎯 What Happens Next?

1. **Community evaluates** your GopherNet's value
2. **Token holders vote** on your emission allocation
3. **If approved**, emissions start flowing immediately
4. **You focus** on delivering value and growing

## 📊 Demonstrating Value

### For Data Providers
- Number of data rows/records
- Data quality and verification methods
- Unique data sources
- API uptime and reliability
- Number of consumers

### For Applications
- Active users (DAU/MAU)
- Revenue generated
- Transactions processed
- User retention
- Innovation delivered

## 🔧 Customization

The template provides a working example. Replace the simulated logic in `operator.go` with your actual service:

```go
// Replace this simulation
func (gn *GopherNet) dataCollectionWorker(id int) {
    // Simulated data collection
}

// With your actual implementation
func (gn *GopherNet) dataCollectionWorker(id int) {
    // Your real data collection logic
    data := gn.scrapeRealData()
    gn.verifyWithTEE(data)
    gn.storeAndServe(data)
}
```

## 📈 Growing Your Allocation

Once approved, you can request increases:

1. **Demonstrate growth** in metrics
2. **Submit update proposal** for higher weight
3. **Show consistent value** delivery
4. **Engage with community** regularly

## 🆘 Need Help?

- 📖 [Full Documentation](README.md)
- 💬 [Discord Community](https://discord.gg/gopher) - #gophernets channel
- 🐛 [Report Issues](https://github.com/gopher-lab/gophernet-template/issues)
- 📊 [Example Dashboards](https://github.com/gopher-lab/gophernet-examples)

## 💡 Pro Tips

1. **Start Small**: Request modest initial allocation (1-5%)
2. **Show Traction First**: Launch and demonstrate value before proposing
3. **Be Transparent**: Share real metrics on your public dashboard
4. **Engage Daily**: Active community participation builds trust
5. **Deliver Consistently**: Reliability matters more than promises

---

**Ready to build the future of data economy?** Your GopherNet journey starts now! 🚀