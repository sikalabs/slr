package proxmox

import (
	"github.com/sikalabs/slr/cmd/training"
	"github.com/spf13/cobra"
)

func init() {
	training.Cmd.AddCommand(Cmd)
}

var Cmd = &cobra.Command{
	Use:     "proxmox",
	Aliases: []string{"pve"},
	Short:   "Proxmox related commands",
}
