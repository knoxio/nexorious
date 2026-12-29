package main

import (
	"bufio"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/drzero42/nexorious/internal/clientops"
	"github.com/drzero42/nexorious/internal/cliui"
)

func newGameEditCmd() *cobra.Command {
	var (
		status, notes, addPlatform, rmPlatform, hoursPlatform                         string
		completionType, completionStatus, mastery, lastPlayed                         string
		retired                                                                       bool
		rating                                                                        int
		hours                                                                         float64
		loved, noLoved                                                                bool
		addTags, rmTags                                                               []string
		useFilter                                                                     bool
		filterStatus, filterTag, filterPlatform                                       string
		filterWishlist                                                                bool
		filterEngagement, filterCompletionType, filterCompletionStatus, filterMastery []string
	)
	cmd := &cobra.Command{
		Use:   "edit <ref…>",
		Short: "Edit one or more games (status, rating, notes, platforms, tags)",
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if loved && noLoved {
				return fmt.Errorf("--loved and --no-loved are mutually exclusive")
			}
			p, c, err := connect(cmd)
			if err != nil {
				return err
			}

			games, err := gamesForRefsOrFilter(cmd, c, p.Key, args, useFilter, clientops.GameFilter{
				Status: filterStatus, Tag: filterTag, Platform: filterPlatform,
				GameStatus: clientops.StatusFacets{Engagement: filterEngagement, CompletionType: filterCompletionType, CompletionStatus: filterCompletionStatus, Mastery: filterMastery},
				Wishlist:   filterWishlist, WishlistSet: cmd.Flags().Changed("filter-wishlist"),
			})
			if err != nil {
				return err
			}
			if len(games) == 0 {
				fmt.Fprintln(out, "No games matched.")
				return nil
			}
			if useFilter || len(games) > 1 {
				ok, err := cliui.Confirm(bufio.NewReader(cmd.InOrStdin()), out,
					fmt.Sprintf("Edit %d game(s)?", len(games)), flagBool(cmd, "yes"))
				if err != nil {
					return err
				}
				if !ok {
					return fmt.Errorf("aborted")
				}
			}

			ch := cmd.Flags().Changed
			var masteryValue, lastPlayedValue *string
			var retiredValue *bool
			if ch("mastery") {
				masteryValue = &mastery
			}
			if ch("last-played") {
				lastPlayedValue = &lastPlayed
			}
			if ch("retired") {
				retiredValue = &retired
			}
			for i := range games {
				u := &games[i]
				if err := clientops.EditOne(cmd.Context(), c, p.Key, u, clientops.EditOpts{
					Status: status, StatusSet: ch("status"),
					CompletionType: completionType, CompletionStatus: completionStatus, Mastery: masteryValue, Retired: retiredValue, LastPlayedAt: lastPlayedValue,
					Rating: rating, RatingSet: ch("rating"),
					Loved: loved, NoLoved: noLoved,
					Notes: notes, NotesSet: ch("notes"),
					AddPlatform: addPlatform, RmPlatform: rmPlatform,
					Hours: hours, HoursSet: ch("hours"), HoursPlatform: hoursPlatform,
					AddTags: addTags, RmTags: rmTags,
				}); err != nil {
					return fmt.Errorf("edit %q (%s): %w", u.Title(), u.ID, err)
				}
				fmt.Fprintf(out, "Updated %q (%s).\n", u.Title(), u.ID)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&status, "status", "", "Set legacy play status")
	f.StringVar(&completionType, "completion-type", "", "Set completion type")
	f.StringVar(&completionStatus, "completion-status", "", "Set explicit completion status")
	f.StringVar(&mastery, "mastery", "", "Set mastery; empty clears it")
	f.BoolVar(&retired, "retired", false, "Set retirement; --retired=false restores")
	f.StringVar(&lastPlayed, "last-played", "", "Set last played RFC3339 timestamp on a platform; empty clears it")
	f.IntVar(&rating, "rating", 0, "Set personal rating 1–5")
	f.BoolVar(&loved, "loved", false, "Mark as loved")
	f.BoolVar(&noLoved, "no-loved", false, "Unmark loved")
	f.StringVar(&notes, "notes", "", "Set personal notes, as HTML, e.g. \"<p>Loved it</p>\"; markup the notes editor does not write is removed")
	f.StringVar(&addPlatform, "add-platform", "", "Add a platform slug (platform[/storefront])")
	f.StringVar(&rmPlatform, "rm-platform", "", "Remove a platform by slug")
	f.Float64Var(&hours, "hours", 0, "Set hours played on a platform")
	f.StringVar(&hoursPlatform, "platform", "", "Platform slug for --hours or --last-played (when the game has several)")
	f.StringArrayVar(&addTags, "tag", nil, "Add a tag (repeatable)")
	f.StringArrayVar(&rmTags, "untag", nil, "Remove a tag (repeatable)")
	f.BoolVar(&useFilter, "filter", false, "Select games by filter instead of refs")
	f.StringVar(&filterStatus, "filter-status", "", "Filter: legacy play status")
	f.StringArrayVar(&filterEngagement, "filter-engagement", nil, "Filter: engagement (repeatable)")
	f.StringArrayVar(&filterCompletionType, "filter-completion-type", nil, "Filter: completion type (repeatable)")
	f.StringArrayVar(&filterCompletionStatus, "filter-completion-status", nil, "Filter: completion status (repeatable)")
	f.StringArrayVar(&filterMastery, "filter-mastery", nil, "Filter: mastery (repeatable)")
	f.StringVar(&filterTag, "filter-tag", "", "Filter: tag name")
	f.StringVar(&filterPlatform, "filter-platform", "", "Filter: platform slug")
	f.BoolVar(&filterWishlist, "filter-wishlist", false, "Filter: only wishlisted")
	return cmd
}
