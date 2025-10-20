module github.com/gopher-lab/gophernet-template

go 1.25

require (
	github.com/labstack/echo/v4 v4.13.4
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/labstack/gommon v0.4.2 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasttemplate v1.2.2 // indirect
	golang.org/x/crypto v0.38.0 // indirect
	golang.org/x/net v0.40.0 // indirect
	golang.org/x/sys v0.33.0 // indirect
	golang.org/x/text v0.25.0 // indirect
	golang.org/x/time v0.11.0 // indirect
)

// Optional dependencies - uncomment as needed for your GopherNet

// For Cosmos SDK integration (if building custom chain interactions)
// require (
//     github.com/cosmos/cosmos-sdk v0.50.3
//     github.com/cosmos/gogoproto v1.4.11
//     google.golang.org/grpc v1.60.0
// )

// For data providers using TEE
// require (
//     github.com/edgelesssys/ego v1.4.1
//     github.com/intel/intel-sgx v0.1.0
// )

// For database support
// require (
//     github.com/lib/pq v1.10.9           // PostgreSQL
//     github.com/go-redis/redis/v8 v8.11.5 // Redis
//     gorm.io/gorm v1.25.5                 // ORM
// )

// For monitoring and metrics
// require (
//     github.com/prometheus/client_golang v1.17.0
//     github.com/sirupsen/logrus v1.9.3
// )
