package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gopkg.in/yaml.v3"
)

// Config represents the GopherNet configuration
type Config struct {
	GopherNetName   string `yaml:"gophernet_name"`
	GopherNetType   string `yaml:"gophernet_type"`
	Description     string `yaml:"description"`
	OperatorAddress string `yaml:"operator_address"`
	ServiceEndpoint string `yaml:"service_endpoint"`
	ServicePort     int    `yaml:"service_port"`
	MaxWorkers      int    `yaml:"max_workers"`
	LogLevel        string `yaml:"log_level"`
	TEEEnabled      bool   `yaml:"tee_enabled"`
	PrometheusPort  int    `yaml:"prometheus_port"`
}

// GopherNet represents your GopherNet service
type GopherNet struct {
	config    Config
	stats     *Statistics
	mu        sync.RWMutex
	startTime time.Time
	echo      *echo.Echo

	// Performance counters
	dataRowsProcessed int64
	activeUsers       sync.Map
	revenueGenerated  int64
	requestsServed    int64
	errorsEncountered int64
}

// Statistics represents public stats for governance/community
type Statistics struct {
	Name          string    `json:"name"`
	Type          string    `json:"type"`
	Description   string    `json:"description"`
	Status        string    `json:"status"`
	StartTime     time.Time `json:"start_time"`
	Uptime        string    `json:"uptime"`
	UptimePercent float64   `json:"uptime_percent"`

	// Data provider stats
	DataRows    int64     `json:"data_rows,omitempty"`
	DataSources int       `json:"data_sources,omitempty"`
	LastUpdate  time.Time `json:"last_data_update,omitempty"`

	// Application stats
	ActiveUsers  int64 `json:"active_users,omitempty"`
	TotalUsers   int64 `json:"total_users,omitempty"`
	Revenue      int64 `json:"revenue_ugoai,omitempty"`
	Transactions int64 `json:"transactions,omitempty"`

	// Common stats
	RequestsServed int64   `json:"requests_served"`
	ErrorRate      float64 `json:"error_rate"`
	Version        string  `json:"version"`

	// Governance info
	EmissionStatus string `json:"emission_status"`
	ProposalID     string `json:"proposal_id,omitempty"`
}

// Response wraps API responses
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

const (
	VERSION = "1.0.0"
)

func main() {
	log.Printf("🚀 Starting GopherNet Operator v%s", VERSION)
	log.Println("📋 Note: This version uses governance-based emissions")

	// Load configuration
	config, err := loadConfig("config.yml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create GopherNet instance
	gn := NewGopherNet(config)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Start services
	gn.Start(ctx)

	// Wait for shutdown signal
	<-shutdown
	log.Println("📛 Shutting down gracefully...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	gn.Stop(shutdownCtx)
}

// NewGopherNet creates a new GopherNet instance
func NewGopherNet(config Config) *GopherNet {
	return &GopherNet{
		config:    config,
		stats:     &Statistics{Version: VERSION},
		startTime: time.Now(),
	}
}

// Start begins all GopherNet services
func (gn *GopherNet) Start(ctx context.Context) {
	log.Printf("🎯 Starting GopherNet: %s (Type: %s)", gn.config.GopherNetName, gn.config.GopherNetType)
	log.Printf("📝 Description: %s", gn.config.Description)
	log.Printf("💼 Operator: %s", gn.config.OperatorAddress)
	log.Println("🏛️ Emissions: Pending governance approval")

	// Initialize stats
	gn.stats.Name = gn.config.GopherNetName
	gn.stats.Type = gn.config.GopherNetType
	gn.stats.Description = gn.config.Description
	gn.stats.Status = "active"
	gn.stats.EmissionStatus = "pending_proposal"

	// Start Echo API server
	go gn.startEchoServer(ctx)

	// Start Prometheus metrics endpoint if enabled
	if gn.config.PrometheusPort > 0 {
		go gn.startPrometheusServer(ctx)
	}

	// Start the appropriate service based on type
	if gn.config.GopherNetType == "data" {
		go gn.runDataProvider(ctx)
	} else {
		go gn.runApplication(ctx)
	}

	// Start stats updater
	go gn.updateStatsPeriodically(ctx)

	log.Println("✅ All services started successfully")
	log.Printf("📊 Public dashboard: http://localhost:%d/dashboard", gn.config.ServicePort)
	log.Printf("📈 API Docs: http://localhost:%d/docs", gn.config.ServicePort)
}

// Stop gracefully stops all services
func (gn *GopherNet) Stop(ctx context.Context) {
	gn.stats.Status = "stopped"

	// The Echo server shutdown is handled by context cancellation in startEchoServer
	// Just log the shutdown
	log.Println("✅ GopherNet stopped")
}

// runDataProvider runs data collection service
func (gn *GopherNet) runDataProvider(ctx context.Context) {
	log.Println("🔍 Starting data provider service...")

	// Simulate data collection with workers
	workers := gn.config.MaxWorkers
	if workers == 0 {
		workers = 10
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			gn.dataCollectionWorker(ctx, workerID)
		}(i)
	}

	log.Printf("📊 Started %d data collection workers", workers)
	gn.stats.DataSources = workers

	// Wait for context cancellation
	<-ctx.Done()
	wg.Wait()
}

// dataCollectionWorker simulates data collection
func (gn *GopherNet) dataCollectionWorker(ctx context.Context, id int) {
	log.Printf("Worker %d: Started", id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker %d: Stopping", id)
			return
		case <-time.After(time.Second * time.Duration(1+rand.Intn(5))):
			// Process "data"
			rows := rand.Intn(1000) + 100
			atomic.AddInt64(&gn.dataRowsProcessed, int64(rows))
			atomic.AddInt64(&gn.requestsServed, 1)

			// Update last data update time
			gn.mu.Lock()
			gn.stats.LastUpdate = time.Now()
			gn.mu.Unlock()

			// Simulate occasional errors
			if rand.Float64() < 0.01 {
				atomic.AddInt64(&gn.errorsEncountered, 1)
			}

			// Log progress periodically
			if atomic.LoadInt64(&gn.requestsServed)%100 == 0 {
				log.Printf("Worker %d: Processed %d total data rows", id, atomic.LoadInt64(&gn.dataRowsProcessed))
			}
		}
	}
}

// runApplication runs application service
func (gn *GopherNet) runApplication(ctx context.Context) {
	log.Println("🛠️ Starting application service...")

	totalUsers := int64(0)

	// Simulate serving application requests
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Millisecond * time.Duration(100+rand.Intn(900))):
				// Track active user
				userID := fmt.Sprintf("user_%d", rand.Intn(10000))
				if _, exists := gn.activeUsers.LoadOrStore(userID, time.Now()); !exists {
					atomic.AddInt64(&totalUsers, 1)
				}

				// Generate revenue (in ugoai)
				revenue := int64(rand.Intn(1000))
				atomic.AddInt64(&gn.revenueGenerated, revenue)
				atomic.AddInt64(&gn.requestsServed, 1)

				// Simulate occasional errors
				if rand.Float64() < 0.02 {
					atomic.AddInt64(&gn.errorsEncountered, 1)
				}
			}
		}
	}()

	// Clean up old active users periodically
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cutoff := time.Now().Add(-5 * time.Minute)
				gn.activeUsers.Range(func(key, value interface{}) bool {
					if value.(time.Time).Before(cutoff) {
						gn.activeUsers.Delete(key)
					}
					return true
				})

				// Update total users
				gn.mu.Lock()
				gn.stats.TotalUsers = totalUsers
				gn.mu.Unlock()
			}
		}
	}()

	log.Println("📱 Application service started")
}

// updateStatsPeriodically updates public statistics
func (gn *GopherNet) updateStatsPeriodically(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			gn.updateStats()
		}
	}
}

// updateStats updates the public statistics
func (gn *GopherNet) updateStats() {
	gn.mu.Lock()
	defer gn.mu.Unlock()

	uptime := time.Since(gn.startTime)
	gn.stats.Uptime = formatDuration(uptime)
	gn.stats.UptimePercent = 99.9 // Simulated high uptime

	errorRate := 0.0
	if requests := atomic.LoadInt64(&gn.requestsServed); requests > 0 {
		errorRate = float64(atomic.LoadInt64(&gn.errorsEncountered)) / float64(requests) * 100
	}

	gn.stats.RequestsServed = atomic.LoadInt64(&gn.requestsServed)
	gn.stats.ErrorRate = errorRate

	if gn.config.GopherNetType == "data" {
		gn.stats.DataRows = atomic.LoadInt64(&gn.dataRowsProcessed)
	} else {
		// Count active users
		activeCount := int64(0)
		gn.activeUsers.Range(func(_, _ interface{}) bool {
			activeCount++
			return true
		})
		gn.stats.ActiveUsers = activeCount
		gn.stats.Revenue = atomic.LoadInt64(&gn.revenueGenerated)
		gn.stats.Transactions = atomic.LoadInt64(&gn.requestsServed)
	}
}

// startEchoServer starts the Echo API server
func (gn *GopherNet) startEchoServer(ctx context.Context) {
	gn.echo = echo.New()

	// Configure Echo
	gn.echo.HideBanner = true
	gn.echo.HidePort = true

	// Add middleware
	gn.echo.Use(middleware.Logger())
	gn.echo.Use(middleware.Recover())
	gn.echo.Use(middleware.CORS())
	gn.echo.Use(middleware.RequestID())

	// API Routes
	api := gn.echo.Group("/api/v1")
	{
		// Health & Status
		api.GET("/health", gn.handleHealth)
		api.GET("/stats", gn.handleStats)
		api.GET("/info", gn.handleInfo)

		// Data Provider Routes (if applicable)
		if gn.config.GopherNetType == "data" {
			data := api.Group("/data")
			data.GET("/latest", gn.handleLatestData)
			data.GET("/sources", gn.handleDataSources)
		}

		// Application Routes (if applicable)
		if gn.config.GopherNetType == "application" {
			app := api.Group("/app")
			app.GET("/users", gn.handleUsers)
			app.GET("/revenue", gn.handleRevenue)
		}
	}

	// Dashboard & Documentation
	gn.echo.GET("/", gn.handleRoot)
	gn.echo.GET("/dashboard", gn.handleDashboard)
	gn.echo.GET("/docs", gn.handleAPIDocs)

	// Prometheus metrics
	gn.echo.GET("/metrics", gn.handleMetrics)

	// Start server
	addr := fmt.Sprintf(":%d", gn.config.ServicePort)
	log.Printf("🌐 Echo API server listening on %s", addr)

	// Start server in a goroutine and handle context cancellation
	go func() {
		if err := gn.echo.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Printf("Echo server error: %v", err)
		}
	}()

	// Wait for context cancellation
	<-ctx.Done()

	// Gracefully shutdown the server with a timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := gn.echo.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error shutting down Echo server: %v", err)
	}
}

// API Handlers

func (gn *GopherNet) handleHealth(c echo.Context) error {
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"status":    "healthy",
			"gophernet": gn.config.GopherNetName,
			"type":      gn.config.GopherNetType,
			"version":   VERSION,
			"uptime":    time.Since(gn.startTime).String(),
		},
	})
}

func (gn *GopherNet) handleStats(c echo.Context) error {
	gn.mu.RLock()
	defer gn.mu.RUnlock()

	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    gn.stats,
	})
}

func (gn *GopherNet) handleInfo(c echo.Context) error {
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"name":        gn.config.GopherNetName,
			"type":        gn.config.GopherNetType,
			"description": gn.config.Description,
			"operator":    gn.config.OperatorAddress,
			"endpoint":    gn.config.ServiceEndpoint,
			"version":     VERSION,
			"api_version": "v1",
		},
	})
}

func (gn *GopherNet) handleLatestData(c echo.Context) error {
	// Example data provider endpoint
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"rows_processed": atomic.LoadInt64(&gn.dataRowsProcessed),
			"last_update":    gn.stats.LastUpdate,
			"data_sources":   gn.stats.DataSources,
		},
	})
}

func (gn *GopherNet) handleDataSources(c echo.Context) error {
	// Example data sources endpoint
	sources := make([]map[string]interface{}, gn.config.MaxWorkers)
	for i := 0; i < gn.config.MaxWorkers; i++ {
		sources[i] = map[string]interface{}{
			"id":     fmt.Sprintf("source_%d", i),
			"status": "active",
			"type":   "web_scraper",
		}
	}

	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    sources,
	})
}

func (gn *GopherNet) handleUsers(c echo.Context) error {
	// Example application users endpoint
	activeCount := int64(0)
	gn.activeUsers.Range(func(_, _ interface{}) bool {
		activeCount++
		return true
	})

	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"active_users": activeCount,
			"total_users":  gn.stats.TotalUsers,
		},
	})
}

func (gn *GopherNet) handleRevenue(c echo.Context) error {
	// Example application revenue endpoint
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"total_revenue": atomic.LoadInt64(&gn.revenueGenerated),
			"currency":      "ugoai",
			"transactions":  atomic.LoadInt64(&gn.requestsServed),
		},
	})
}

func (gn *GopherNet) handleRoot(c echo.Context) error {
	return c.HTML(http.StatusOK, fmt.Sprintf(`
		<h1>🚀 %s GopherNet</h1>
		<p>%s</p>
		<ul>
			<li><a href="/dashboard">📊 Dashboard</a></li>
			<li><a href="/docs">📚 API Documentation</a></li>
			<li><a href="/api/v1/stats">📈 Stats API</a></li>
			<li><a href="/api/v1/health">🏥 Health Check</a></li>
		</ul>
	`, gn.config.GopherNetName, gn.config.Description))
}

func (gn *GopherNet) handleDashboard(c echo.Context) error {
	gn.mu.RLock()
	defer gn.mu.RUnlock()

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>%s - GopherNet Dashboard</title>
    <style>
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; margin: 0; background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); }
        .container { max-width: 1200px; margin: 40px auto; background: white; padding: 30px; border-radius: 15px; box-shadow: 0 20px 60px rgba(0,0,0,0.2); }
        h1 { color: #333; margin-bottom: 10px; }
        .subtitle { color: #666; margin-bottom: 30px; }
        .metrics { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin: 30px 0; }
        .metric { padding: 20px; background: linear-gradient(135deg, #f5f7fa 0%%, #c3cfe2 100%%); border-radius: 10px; }
        .metric h3 { margin: 0 0 10px 0; color: #555; font-size: 14px; text-transform: uppercase; }
        .metric .value { font-size: 28px; color: #667eea; font-weight: bold; }
        .status-active { color: #27ae60; }
        .info-box { background: #f8f9fa; padding: 20px; border-radius: 10px; margin: 20px 0; border-left: 4px solid #667eea; }
        .governance-box { background: #fff3cd; padding: 20px; border-radius: 10px; margin: 20px 0; border-left: 4px solid #ffc107; }
    </style>
    <script>
        async function refreshStats() {
            const response = await fetch('/api/v1/stats');
            const data = await response.json();
            const stats = data.data;
            document.getElementById('data-rows').textContent = stats.data_rows?.toLocaleString() || stats.active_users?.toLocaleString() || '0';
            document.getElementById('requests').textContent = stats.requests_served?.toLocaleString() || '0';
            document.getElementById('uptime').textContent = stats.uptime_percent?.toFixed(2) + '%%' || '0%%';
            document.getElementById('error-rate').textContent = stats.error_rate?.toFixed(2) + '%%' || '0%%';
        }
        setInterval(refreshStats, 5000);
    </script>
</head>
<body>
    <div class="container">
        <h1>🚀 %s</h1>
        <div class="subtitle">%s</div>
        
        <div class="info-box">
            <strong>Type:</strong> %s | 
            <strong>Status:</strong> <span class="status-active">● %s</span> | 
            <strong>Version:</strong> %s
        </div>
        
        <div class="governance-box">
            <h3>🏛️ Governance Status</h3>
            <p><strong>Emission Status:</strong> %s</p>
            <p><strong>Proposal ID:</strong> %s</p>
            <p>Submit a governance proposal to receive emission rewards. The community will vote based on the value your GopherNet provides.</p>
        </div>
        
        <h2>📊 Live Performance Metrics</h2>
        <div class="metrics">
            <div class="metric">
                <h3>%s</h3>
                <div class="value" id="data-rows">%d</div>
            </div>
            <div class="metric">
                <h3>Requests Served</h3>
                <div class="value" id="requests">%d</div>
            </div>
            <div class="metric">
                <h3>Uptime</h3>
                <div class="value" id="uptime">%.2f%%</div>
            </div>
            <div class="metric">
                <h3>Error Rate</h3>
                <div class="value" id="error-rate">%.2f%%</div>
            </div>
        </div>
        
        <div class="info-box">
            <h3>📡 API Endpoints</h3>
            <ul>
                <li><a href="/api/v1/stats">/api/v1/stats</a> - JSON statistics</li>
                <li><a href="/api/v1/health">/api/v1/health</a> - Health check</li>
                <li><a href="/api/v1/info">/api/v1/info</a> - Service information</li>
                <li><a href="/docs">/docs</a> - Interactive API documentation</li>
            </ul>
        </div>
        
        <div class="info-box">
            <h3>🤝 Join the Gopher Ecosystem</h3>
            <p>This GopherNet is part of the Gopher data economy. Learn more at <a href="https://gopher.ai">gopher.ai</a></p>
        </div>
    </div>
</body>
</html>
	`,
		gn.config.GopherNetName,
		gn.config.GopherNetName,
		gn.config.Description,
		strings.Title(gn.config.GopherNetType),
		gn.stats.Status,
		VERSION,
		gn.stats.EmissionStatus,
		getProposalID(gn.stats.ProposalID),
		getMainMetricLabel(gn.config.GopherNetType),
		getMainMetricValue(gn),
		gn.stats.RequestsServed,
		gn.stats.UptimePercent,
		gn.stats.ErrorRate,
	)

	return c.HTML(http.StatusOK, html)
}

func (gn *GopherNet) handleAPIDocs(c echo.Context) error {
	// Interactive API documentation
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>%s - API Documentation</title>
    <style>
        body { font-family: 'Monaco', 'Menlo', monospace; margin: 20px; background: #1e1e1e; color: #d4d4d4; }
        h1, h2 { color: #569cd6; }
        .endpoint { background: #2d2d30; padding: 15px; margin: 10px 0; border-radius: 5px; border-left: 3px solid #569cd6; }
        .method { font-weight: bold; color: #4ec9b0; }
        .path { color: #ce9178; }
        .description { margin-top: 5px; color: #608b4e; }
        pre { background: #1e1e1e; padding: 10px; border-radius: 3px; overflow-x: auto; }
        code { color: #d7ba7d; }
        .try-it { background: #007acc; color: white; padding: 5px 10px; border: none; border-radius: 3px; cursor: pointer; margin-top: 10px; }
        .try-it:hover { background: #005a9e; }
    </style>
</head>
<body>
    <h1>🚀 %s API Documentation</h1>
    <p>RESTful API v1 for %s</p>
    
    <h2>Base URL</h2>
    <code>http://localhost:%d/api/v1</code>
    
    <h2>Endpoints</h2>
    
    <div class="endpoint">
        <span class="method">GET</span> <span class="path">/health</span>
        <div class="description">Health check endpoint</div>
        <button class="try-it" onclick="tryEndpoint('/api/v1/health')">Try it</button>
    </div>
    
    <div class="endpoint">
        <span class="method">GET</span> <span class="path">/stats</span>
        <div class="description">Get current statistics and metrics</div>
        <button class="try-it" onclick="tryEndpoint('/api/v1/stats')">Try it</button>
    </div>
    
    <div class="endpoint">
        <span class="method">GET</span> <span class="path">/info</span>
        <div class="description">Get service information</div>
        <button class="try-it" onclick="tryEndpoint('/api/v1/info')">Try it</button>
    </div>
    %s
    
    <h2>Response Format</h2>
    <pre><code>{
    "success": true,
    "data": { ... },
    "error": null
}</code></pre>
    
    <script>
        async function tryEndpoint(path) {
            try {
                const response = await fetch(path);
                const data = await response.json();
                alert(JSON.stringify(data, null, 2));
            } catch (error) {
                alert('Error: ' + error.message);
            }
        }
    </script>
</body>
</html>
	`,
		gn.config.GopherNetName,
		gn.config.GopherNetName,
		gn.config.Description,
		gn.config.ServicePort,
		gn.getTypeSpecificDocs(),
	)

	return c.HTML(http.StatusOK, html)
}

func (gn *GopherNet) handleMetrics(c echo.Context) error {
	gn.mu.RLock()
	defer gn.mu.RUnlock()

	// Prometheus format metrics
	metrics := fmt.Sprintf(`# HELP gophernet_uptime_percent Uptime percentage
# TYPE gophernet_uptime_percent gauge
gophernet_uptime_percent{name="%s"} %f

# HELP gophernet_requests Total requests served
# TYPE gophernet_requests counter
gophernet_requests{name="%s"} %d

# HELP gophernet_error_rate Error rate percentage
# TYPE gophernet_error_rate gauge
gophernet_error_rate{name="%s"} %f
`,
		gn.config.GopherNetName, gn.stats.UptimePercent,
		gn.config.GopherNetName, gn.stats.RequestsServed,
		gn.config.GopherNetName, gn.stats.ErrorRate,
	)

	if gn.config.GopherNetType == "data" {
		metrics += fmt.Sprintf(`
# HELP gophernet_data_rows Total data rows processed
# TYPE gophernet_data_rows counter
gophernet_data_rows{name="%s"} %d
`, gn.config.GopherNetName, gn.stats.DataRows)
	} else {
		metrics += fmt.Sprintf(`
# HELP gophernet_active_users Number of active users
# TYPE gophernet_active_users gauge
gophernet_active_users{name="%s"} %d

# HELP gophernet_revenue Revenue generated in ugoai
# TYPE gophernet_revenue counter
gophernet_revenue{name="%s"} %d
`,
			gn.config.GopherNetName, gn.stats.ActiveUsers,
			gn.config.GopherNetName, gn.stats.Revenue,
		)
	}

	return c.String(http.StatusOK, metrics)
}

func (gn *GopherNet) getTypeSpecificDocs() string {
	if gn.config.GopherNetType == "data" {
		return `
    <div class="endpoint">
        <span class="method">GET</span> <span class="path">/data/latest</span>
        <div class="description">Get latest processed data information</div>
        <button class="try-it" onclick="tryEndpoint('/api/v1/data/latest')">Try it</button>
    </div>
    
    <div class="endpoint">
        <span class="method">GET</span> <span class="path">/data/sources</span>
        <div class="description">List all data sources</div>
        <button class="try-it" onclick="tryEndpoint('/api/v1/data/sources')">Try it</button>
    </div>`
	}

	return `
    <div class="endpoint">
        <span class="method">GET</span> <span class="path">/app/users</span>
        <div class="description">Get user statistics</div>
        <button class="try-it" onclick="tryEndpoint('/api/v1/app/users')">Try it</button>
    </div>
    
    <div class="endpoint">
        <span class="method">GET</span> <span class="path">/app/revenue</span>
        <div class="description">Get revenue information</div>
        <button class="try-it" onclick="tryEndpoint('/api/v1/app/revenue')">Try it</button>
    </div>`
}

// startPrometheusServer starts dedicated Prometheus metrics endpoint
func (gn *GopherNet) startPrometheusServer(ctx context.Context) {
	mux := http.NewServeMux()

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		gn.mu.RLock()
		defer gn.mu.RUnlock()

		// Export in Prometheus format
		fmt.Fprintf(w, "# HELP gophernet_uptime_percent Uptime percentage\n")
		fmt.Fprintf(w, "# TYPE gophernet_uptime_percent gauge\n")
		fmt.Fprintf(w, "gophernet_uptime_percent{name=\"%s\"} %f\n", gn.config.GopherNetName, gn.stats.UptimePercent)

		if gn.config.GopherNetType == "data" {
			fmt.Fprintf(w, "# HELP gophernet_data_rows Total data rows processed\n")
			fmt.Fprintf(w, "# TYPE gophernet_data_rows counter\n")
			fmt.Fprintf(w, "gophernet_data_rows{name=\"%s\"} %d\n", gn.config.GopherNetName, gn.stats.DataRows)
		} else {
			fmt.Fprintf(w, "# HELP gophernet_active_users Number of active users\n")
			fmt.Fprintf(w, "# TYPE gophernet_active_users gauge\n")
			fmt.Fprintf(w, "gophernet_active_users{name=\"%s\"} %d\n", gn.config.GopherNetName, gn.stats.ActiveUsers)

			fmt.Fprintf(w, "# HELP gophernet_revenue Revenue generated in ugoai\n")
			fmt.Fprintf(w, "# TYPE gophernet_revenue counter\n")
			fmt.Fprintf(w, "gophernet_revenue{name=\"%s\"} %d\n", gn.config.GopherNetName, gn.stats.Revenue)
		}

		fmt.Fprintf(w, "# HELP gophernet_requests Total requests served\n")
		fmt.Fprintf(w, "# TYPE gophernet_requests counter\n")
		fmt.Fprintf(w, "gophernet_requests{name=\"%s\"} %d\n", gn.config.GopherNetName, gn.stats.RequestsServed)

		fmt.Fprintf(w, "# HELP gophernet_error_rate Error rate percentage\n")
		fmt.Fprintf(w, "# TYPE gophernet_error_rate gauge\n")
		fmt.Fprintf(w, "gophernet_error_rate{name=\"%s\"} %f\n", gn.config.GopherNetName, gn.stats.ErrorRate)
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", gn.config.PrometheusPort),
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		server.Close()
	}()

	log.Printf("📊 Prometheus metrics endpoint on :%d", gn.config.PrometheusPort)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Prometheus server error: %v", err)
	}
}

// Helper functions

func loadConfig(filename string) (Config, error) {
	var config Config

	file, err := os.ReadFile(filename)
	if err != nil {
		return config, fmt.Errorf("reading config file: %w", err)
	}

	if err := yaml.Unmarshal(file, &config); err != nil {
		return config, fmt.Errorf("parsing config: %w", err)
	}

	// Set defaults
	if config.ServicePort == 0 {
		config.ServicePort = 8080
	}
	if config.MaxWorkers == 0 {
		config.MaxWorkers = 10
	}

	return config, nil
}

func formatDuration(d time.Duration) string {
	days := d / (24 * time.Hour)
	hours := (d % (24 * time.Hour)) / time.Hour
	minutes := (d % time.Hour) / time.Minute

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

func getProposalID(id string) string {
	if id == "" {
		return "Not yet submitted"
	}
	return id
}

func getMainMetricLabel(gopherNetType string) string {
	if gopherNetType == "data" {
		return "Data Rows Processed"
	}
	return "Active Users"
}

func getMainMetricValue(gn *GopherNet) int64 {
	if gn.config.GopherNetType == "data" {
		return gn.stats.DataRows
	}
	return gn.stats.ActiveUsers
}
