package plugin

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/stripe/stripe-cli/pkg/stripe"
)

const verboseFlagName = "verbose"

func addVerboseFlag(cmd *cobra.Command) {
	cmd.Flags().Bool(verboseFlagName, false, "Print the headers of the requests made to look up and download plugins")
}

// enableVerboseRequests marks cmd's context when --verbose was passed, so the
// metadata and download requests made on its behalf print their headers. It has
// to run before the command reads its context.
func enableVerboseRequests(cmd *cobra.Command) {
	if verbose, err := cmd.Flags().GetBool(verboseFlagName); err != nil || !verbose {
		return
	}

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	cmd.SetContext(stripe.WithVerboseRequests(ctx))
}
