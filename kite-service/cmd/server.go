package cmd

import (
	"github.com/kitecloud/kite/kite-service/internal/entry/server"
	"github.com/urfave/cli/v2"
)

var serverCMD = cli.Command{
	Name:  "server",
	Usage: "Manage the Kite server.",
	Subcommands: []*cli.Command{
		{
			Name:  "start",
			Usage: "Start the Kite server.",
			Flags: []cli.Flag{
				&cli.IntFlag{
					Name:  "cluster_count",
					Usage: "The number of clusters to use.",
					Value: 1,
				},
				&cli.IntFlag{
					Name:  "cluster_index",
					Usage: "The index of the cluster to use.",
					Value: 0,
				},
			},
			Action: func(ctx *cli.Context) error {
				clusterCount := ctx.Int("cluster_count")
				clusterIndex := ctx.Int("cluster_index")
				return server.StartServer(ctx.Context, clusterCount, clusterIndex)
			},
		},
	},
}
