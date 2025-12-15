package cli

import (
	"errors"
	"io"
	"path/filepath"
	"strings"

	kingpin "github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/common/promslog"
	logflag "github.com/prometheus/common/promslog/flag"
	"github.com/prometheus/exporter-toolkit/web"
	webflag "github.com/prometheus/exporter-toolkit/web/kingpinflag"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/metrics"
	metricflag "github.com/UiP9AV6Y/prometheus-probe-exporter/internal/metrics/flag"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/version"
)

var (
	defaultAddress    = ":9208"
	defaultConfigFile = "probe.yml"
	errUnmarshal      = errors.New("unable to unmarshal commandline arguments")
)

type Context struct {
	Validate   bool
	ConfigFile string

	SecretsEnvPrefix string

	MetricsConfig *metrics.Config
	WebConfig     *web.FlagConfig

	LogConfig      *promslog.Config
	PingLogConfig  *promslog.Config
	ProbeLogConfig *promslog.Config
}

func ParseContext(argv []string, o, e io.Writer) (result *Context, err error) {
	self := filepath.Base(argv[0])
	fs := kingpin.New(self, "Prometheus Probe Exporter")
	result = &Context{
		LogConfig: &promslog.Config{
			Level:  promslog.NewLevel(),
			Writer: e,
		},
		PingLogConfig: &promslog.Config{
			Level:  promslog.NewLevel(),
			Writer: e,
		},
		ProbeLogConfig: &promslog.Config{
			Level:  promslog.NewLevel(),
			Writer: e,
		},
		MetricsConfig: &metrics.Config{},
		WebConfig:     webflag.AddFlags(fs, defaultAddress),
	}

	metricflag.AddFlags(fs, result.MetricsConfig)
	logflag.AddFlags(fs, result.LogConfig)
	fs.Flag("log.ping",
		"Log level for health request logs. One of: ["+
			strings.Join(promslog.LevelFlagOptions, ", ")+"]").
		Default("info").HintOptions(promslog.LevelFlagOptions...).
		SetValue(result.PingLogConfig.Level)
	fs.Flag("log.prober",
		"Log level for probe request logs. One of: ["+
			strings.Join(promslog.LevelFlagOptions, ", ")+"]").
		Default("info").HintOptions(promslog.LevelFlagOptions...).
		SetValue(result.ProbeLogConfig.Level)
	fs.Flag("config.file", "Probe exporter configuration file.").
		Default(defaultConfigFile).
		ExistingFileVar(&result.ConfigFile)
	fs.Flag("config.check", "If true validate the config file and then exit.").
		BoolVar(&result.Validate)
	fs.Flag("secrets.env-prefix", "Prefix for environment variables containing secrets").
		PlaceHolder("PREFIX").
		StringVar(&result.SecretsEnvPrefix)

	fs.ErrorWriter(e)
	fs.UsageWriter(o)
	fs.DefaultEnvars()
	fs.Version(version.Version())
	fs.HelpFlag.Short('h')
	fs.Terminate(func(c int) {
		result = nil

		if c != 0 {
			err = errUnmarshal
		}
	})

	if _, pErr := fs.Parse(argv[1:]); pErr != nil {
		fs.Errorf("%v", pErr)
		fs.Usage(argv[1:])

		return nil, pErr
	} else if result == nil {
		return
	}

	result.ProbeLogConfig.Format = result.LogConfig.Format
	result.ProbeLogConfig.Style = result.LogConfig.Style
	result.PingLogConfig.Format = result.LogConfig.Format
	result.PingLogConfig.Style = result.LogConfig.Style

	return
}
