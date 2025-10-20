#!/bin/bash

# GopherNet Initialization Script
# Sets up your GopherNet and prepares governance proposal

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}           🚀 GopherNet Setup & Configuration 🚀              ${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}\n"

# Check if config file exists
if [ ! -f "config.yml" ]; then
    echo -e "${RED}❌ config.yml not found!${NC}"
    echo -e "${YELLOW}Creating from example...${NC}"
    if [ -f "config.yml.example" ]; then
        cp config.yml.example config.yml
        echo -e "${GREEN}✅ Created config.yml from example${NC}"
        echo -e "${YELLOW}Please edit config.yml with your details and run this script again.${NC}"
        exit 1
    else
        echo -e "${RED}❌ config.yml.example not found either!${NC}"
        exit 1
    fi
fi

# Parse config.yml (simple grep approach)
GOPHERNET_NAME=$(grep "gophernet_name:" config.yml | cut -d'"' -f2 | tr -d ' ')
GOPHERNET_TYPE=$(grep "gophernet_type:" config.yml | cut -d'"' -f2 | tr -d ' ')
DESCRIPTION=$(grep "description:" config.yml | cut -d'"' -f2)
OPERATOR_ADDRESS=$(grep "operator_address:" config.yml | cut -d'"' -f2 | tr -d ' ')
SERVICE_ENDPOINT=$(grep "service_endpoint:" config.yml | cut -d'"' -f2 | tr -d ' ')
CHAIN_ID=$(grep "chain_id:" config.yml | cut -d'"' -f2 | tr -d ' ')

# Validate required fields
echo -e "${BLUE}📋 Validating configuration...${NC}"

if [ -z "$GOPHERNET_NAME" ]; then
    echo -e "${RED}❌ Missing gophernet_name in config.yml${NC}"
    exit 1
fi

if [ -z "$OPERATOR_ADDRESS" ]; then
    echo -e "${RED}❌ Missing operator_address in config.yml${NC}"
    exit 1
fi

if [ "$GOPHERNET_TYPE" != "data" ] && [ "$GOPHERNET_TYPE" != "application" ]; then
    echo -e "${RED}❌ Invalid gophernet_type. Must be 'data' or 'application'${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Configuration valid${NC}\n"

# Display configuration
echo -e "${BLUE}📊 GopherNet Configuration:${NC}"
echo -e "  Name:        ${GREEN}$GOPHERNET_NAME${NC}"
echo -e "  Type:        ${GREEN}$GOPHERNET_TYPE${NC}"
echo -e "  Description: ${GREEN}$DESCRIPTION${NC}"
echo -e "  Operator:    ${GREEN}$OPERATOR_ADDRESS${NC}"
echo -e "  Endpoint:    ${GREEN}$SERVICE_ENDPOINT${NC}"
echo -e "  Chain:       ${GREEN}$CHAIN_ID${NC}\n"

# Create governance proposal template
echo -e "${BLUE}📝 Creating governance proposal template...${NC}"

# Calculate module name (add gophernet_ prefix)
MODULE_NAME="gophernet_${GOPHERNET_NAME//-/_}"

cat > add-emission-proposal.json << EOF
{
  "title": "Add $GOPHERNET_NAME to Emission Recipients",
  "summary": "$DESCRIPTION",
  "messages": [
    {
      "@type": "/gopher.emissions.v1.MsgAddEmissionDestination",
      "authority": "gopher10d07y265gmmuvt4z0w9aw880jnsr700j8k2n3r",
      "module": "$MODULE_NAME",
      "weight": "0.00",
      "description": "$DESCRIPTION",
      "reason": "New GopherNet providing value to the ecosystem"
    }
  ],
  "metadata": "ipfs://CID_OF_DETAILED_PROPOSAL",
  "deposit": "10000000ugoai"
}
EOF

echo -e "${GREEN}✅ Created add-emission-proposal.json${NC}\n"

# Create update proposal template (for requesting weight changes)
cat > update-emission-proposal.json << EOF
{
  "title": "Update $GOPHERNET_NAME Emission Allocation",
  "summary": "Request to adjust emission weight based on demonstrated value",
  "messages": [
    {
      "@type": "/gopher.emissions.v1.MsgUpdateEmissionSplit",
      "authority": "gopher10d07y265gmmuvt4z0w9aw880jnsr700j8k2n3r",
      "destinations": ["fee_collector", "$MODULE_NAME"],
      "weights": ["0.90", "0.10"],
      "reason": "Adjusting weights based on $GOPHERNET_NAME performance"
    }
  ],
  "metadata": "ipfs://CID_OF_DETAILED_PROPOSAL",
  "deposit": "10000000ugoai"
}
EOF

echo -e "${GREEN}✅ Created update-emission-proposal.json${NC}\n"

# Create proposal submission script
cat > create-proposal.sh << 'EOF'
#!/bin/bash

echo "🚀 GopherNet Governance Proposal Submission"
echo ""
echo "Choose proposal type:"
echo "1) Initial emission allocation (new GopherNet)"
echo "2) Update emission weight (existing GopherNet)"
echo ""
read -p "Enter choice (1 or 2): " choice

if [ "$choice" = "1" ]; then
    PROPOSAL_FILE="add-emission-proposal.json"
    echo "📝 Using add-emission-proposal.json"
elif [ "$choice" = "2" ]; then
    PROPOSAL_FILE="update-emission-proposal.json"
    echo "📝 Using update-emission-proposal.json"
else
    echo "❌ Invalid choice"
    exit 1
fi

echo ""
echo "⚠️  IMPORTANT: Before submitting your proposal:"
echo "   1. Update the proposal JSON with your requested weight"
echo "   2. Upload detailed documentation to IPFS and update metadata field"
echo "   3. Ensure you have 10 GOAI for the deposit"
echo ""
read -p "Have you completed these steps? (y/n): " ready

if [ "$ready" != "y" ]; then
    echo "Please complete the steps and try again."
    exit 1
fi

echo ""
echo "Submitting proposal..."
echo ""

# Submit the proposal
gopherd tx gov submit-proposal $PROPOSAL_FILE \
    --from operator \
    --chain-id gopher-mainnet \
    --gas auto \
    --gas-adjustment 1.5

echo ""
echo "✅ Proposal submitted! Next steps:"
echo "   1. Note your proposal ID from the transaction"
echo "   2. Share your proposal with the community"
echo "   3. Rally support and votes"
echo ""
echo "Check proposal status:"
echo "   gopherd query gov proposal <proposal-id>"
echo ""
echo "Vote on your own proposal:"
echo "   gopherd tx gov vote <proposal-id> yes --from operator"
EOF

chmod +x create-proposal.sh
echo -e "${GREEN}✅ Created create-proposal.sh${NC}\n"

# Create Docker build files if they don't exist
if [ ! -f "Dockerfile" ]; then
    echo -e "${BLUE}🐳 Creating Dockerfile...${NC}"
    
    cat > Dockerfile << 'EOF'
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY operator.go .
COPY go.mod go.sum ./
RUN go mod download
RUN go build -o gophernet-operator operator.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates bash curl jq
WORKDIR /root/
COPY --from=builder /app/gophernet-operator .
COPY config.yml .

EXPOSE 8080 9090

CMD ["./gophernet-operator"]
EOF
    
    echo -e "${GREEN}✅ Created Dockerfile${NC}\n"
fi

# Create example public dashboard template
echo -e "${BLUE}📊 Creating public dashboard template...${NC}"

cat > public-dashboard.html << 'EOF'
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>GopherNet Dashboard</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { max-width: 1200px; margin: 0 auto; background: white; padding: 20px; border-radius: 10px; }
        h1 { color: #333; }
        .metric { display: inline-block; margin: 20px; padding: 20px; background: #f9f9f9; border-radius: 5px; }
        .metric h3 { margin: 0; color: #666; }
        .metric .value { font-size: 2em; color: #2ecc71; font-weight: bold; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 GopherNet Public Dashboard</h1>
        <p>Share your GopherNet's performance with the community!</p>
        
        <div class="metrics">
            <div class="metric">
                <h3>Status</h3>
                <div class="value">🟢 Active</div>
            </div>
            <div class="metric">
                <h3>Uptime</h3>
                <div class="value">99.9%</div>
            </div>
            <div class="metric">
                <h3>Data Processed</h3>
                <div class="value">10M rows</div>
            </div>
            <div class="metric">
                <h3>Active Users</h3>
                <div class="value">5,420</div>
            </div>
        </div>
        
        <h2>📈 Performance Metrics</h2>
        <p>Update this dashboard with your real metrics to demonstrate value to the community.</p>
        
        <h2>🏛️ Governance</h2>
        <p>Current Emission Allocation: Pending Approval</p>
        <p>Proposal ID: #<span id="proposal-id">TBD</span></p>
    </div>
    
    <script>
        // Add real-time updates here
        setInterval(() => {
            // Fetch metrics from your API
            fetch('/metrics')
                .then(res => res.json())
                .then(data => {
                    // Update dashboard
                });
        }, 5000);
    </script>
</body>
</html>
EOF

echo -e "${GREEN}✅ Created public-dashboard.html${NC}\n"

# Final instructions
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${GREEN}            🎉 GopherNet Setup Complete! 🎉                  ${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}\n"

echo -e "${BLUE}📋 Next Steps:${NC}\n"

echo -e "1. ${YELLOW}Build and launch your GopherNet:${NC}"
echo -e "   ${GREEN}docker-compose up -d${NC}\n"

echo -e "2. ${YELLOW}Verify it's running:${NC}"
echo -e "   ${GREEN}curl http://localhost:8080/health${NC}\n"

echo -e "3. ${YELLOW}Customize your service:${NC}"
echo -e "   - Edit operator.go to add your actual business logic"
echo -e "   - Update public-dashboard.html with real metrics\n"

echo -e "4. ${YELLOW}Prepare your governance proposal:${NC}"
echo -e "   - Edit add-emission-proposal.json with requested weight"
echo -e "   - Create detailed documentation (whitepaper, metrics)"
echo -e "   - Upload docs to IPFS and update metadata field\n"

echo -e "5. ${YELLOW}Submit proposal when ready:${NC}"
echo -e "   ${GREEN}./create-proposal.sh${NC}\n"

echo -e "6. ${YELLOW}Rally community support:${NC}"
echo -e "   - Share your dashboard: http://your-domain.com/dashboard"
echo -e "   - Post in Discord/Twitter about your GopherNet"
echo -e "   - Demonstrate clear value to the ecosystem\n"

echo -e "${BLUE}📚 Documentation:${NC} https://docs.gopher.ai/gophernets"
echo -e "${BLUE}💬 Support:${NC} https://discord.gg/gopher\n"

echo -e "${GREEN}Good luck with your GopherNet! 🚀${NC}\n"