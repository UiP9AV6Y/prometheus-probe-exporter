package flag

import (
	kingpin "github.com/alecthomas/kingpin/v2"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/metrics"
)

const (
	CollectorGolangFlagName  = "collector.golang"
	CollectorProcessFlagName = "collector.process"
	CollectorVersionFlagName = "collector.version"
)

const (
	CollectorGolangFlagHelp  = "Collect and expose Golang metrics."
	CollectorProcessFlagHelp = "Collect and expose process metrics."
	CollectorVersionFlagHelp = "Collect and expose version metrics."
)

func AddFlags(a *kingpin.Application, config *metrics.Config) {
	a.Flag(CollectorGolangFlagName, CollectorGolangFlagHelp).
		BoolVar(&config.CollectGolangMetrics)
	a.Flag(CollectorProcessFlagName, CollectorProcessFlagHelp).
		BoolVar(&config.CollectProcessMetrics)
	a.Flag(CollectorVersionFlagName, CollectorVersionFlagHelp).
		BoolVar(&config.CollectVersionMetrics)
}
