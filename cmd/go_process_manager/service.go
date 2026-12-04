package main

import (
	"context"
	"log"

	"github.com/kardianos/service"
	"github.com/lzh-1625/go_process_manager/config"
	"github.com/lzh-1625/go_process_manager/internal/app"
	"github.com/spf13/cobra"
	"go.uber.org/fx"
)

func init() {
	rootCmd.AddCommand(serviceCmd)
}

func init() {
	serviceCmd.AddCommand(
		serviceInstallCmd,
		serviceUninstallCmd,
		serviceStartCmd,
		serviceStopCmd,
		serviceRestartCmd,
		serviceRunCmd,
	)
}

var serviceCmd = &cobra.Command{
	Use:   "service",
	Short: "Manage gpm as a system service",
	Long: `Manage gpm through the operating system's service manager.

Use these sub-commands to install gpm so it starts automatically at boot,
or to start/stop/restart the background service from the command line.`,
	Example: `  gpm service install      # register gpm as a system service
  gpm service start        # start the service
  gpm service restart      # restart the service`,
}

var serviceInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install gpm as a system service",
	Long: `Register gpm as a system service with the gpm configuration directory
as its working directory. After installing, use "gpm service start" to launch it.`,
	Run: serviceAction,
}

var serviceUninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall the gpm system service",
	Long:  `Remove the gpm service registration from the operating system.`,
	Run:   serviceAction,
}

var serviceStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the gpm system service",
	Long:  `Start the previously installed gpm system service in the background.`,
	Run:   serviceAction,
}

var serviceStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the gpm system service",
	Long:  `Gracefully stop the running gpm system service.`,
	Run:   serviceAction,
}

var serviceRestartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart the gpm system service",
	Long:  `Stop and start the gpm system service. Useful after upgrading or changing the configuration.`,
	Run:   serviceAction,
}

var serviceRunCmd = &cobra.Command{
	Use:    "run",
	Short:  "Run gpm as a system service",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE:   runService,
}

func serviceConfig() *service.Config {
	cf := &service.Config{
		Name:             "gpm",
		DisplayName:      "Go Process Manager",
		Description:      "Go Process Manager service",
		Arguments:        []string{"service", "run"},
		WorkingDirectory: config.CF.ConfigDir,
	}
	return cf
}

func serviceAction(cmd *cobra.Command, args []string) {
	svc, err := service.New(&Service{}, serviceConfig())
	if err != nil {
		log.Panic(err)
	}

	err = service.Control(svc, cmd.Use)
	if err != nil {
		log.Panic(err)
	}
	log.Println(cmd.Use, "success")

}

func runService(_ *cobra.Command, _ []string) error {
	svc, err := service.New(&Service{}, serviceConfig())
	if err != nil {
		return err
	}
	if err := svc.Run(); err != nil {
		return err
	}
	return nil
}

type Service struct {
	app *fx.App
}

func (s *Service) Start(_ service.Service) error {
	s.app = app.NewApp(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), s.app.StartTimeout())
	defer cancel()
	return s.app.Start(ctx)
}

func (s *Service) Stop(_ service.Service) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.app.StopTimeout())
	defer cancel()
	return s.app.Stop(ctx)
}
