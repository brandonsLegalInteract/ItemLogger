package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newAttachmentCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "attachment <subcommand>",
		Short: "Manage work item attachments",
		Long: `Manage work item attachments.

Subcommands:
  list <workitem-id>                  List attachments on a work item
  info <workitem-id> [attachment-id]  Get metadata (file type, AI processability)
  get <attachment-id> [--output]      Download attachment to file
  upload <file> [--to id] [--comment] Upload file, optionally link to work item
  link <workitem-id> <url>            Link uploaded attachment to work item`,
	}
	c.AddCommand(
		newAttachmentListCmd(),
		newAttachmentInfoCmd(),
		newAttachmentGetCmd(),
		newAttachmentUploadCmd(),
		newAttachmentLinkCmd(),
	)
	return c
}

func newAttachmentListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <workitem-id>",
		Short: "List attachments on a work item",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			result, err := svc.GetAttachments(id)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newAttachmentInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info <workitem-id> [attachment-id]",
		Short: "Get attachment metadata including file type and AI processability",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			attachmentId := ""
			if len(args) > 1 {
				attachmentId = args[1]
			}
			result, err := svc.GetAttachmentInfo(id, attachmentId)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newAttachmentGetCmd() *cobra.Command {
	var output string

	c := &cobra.Command{
		Use:   "get <attachment-id>",
		Short: "Download an attachment to a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.DownloadAttachmentToFile(args[0], output)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().StringVar(&output, "output", "", "Download destination path")
	return c
}

func newAttachmentUploadCmd() *cobra.Command {
	var toId int
	var comment string

	c := &cobra.Command{
		Use:   "upload <file-path>",
		Short: "Upload a file and optionally link it to a work item",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			uploadResult, err := svc.UploadAttachment(args[0])
			if err != nil {
				return err
			}

			if toId > 0 {
				var uploaded struct {
					URL string `json:"url"`
				}
				if jsonErr := json.Unmarshal([]byte(uploadResult), &uploaded); jsonErr == nil && uploaded.URL != "" {
					linkResult, linkErr := svc.LinkAttachmentToWorkItem(toId, uploaded.URL, comment)
					if linkErr != nil {
						return linkErr
					}
					fmt.Printf("Uploaded and linked to work item %d:\n%s\n", toId, linkResult)
					return nil
				}
			}

			fmt.Println(uploadResult)
			return nil
		},
	}
	c.Flags().IntVar(&toId, "to", 0, "Work item ID to link attachment to")
	c.Flags().StringVar(&comment, "comment", "", "Comment for the attachment")
	return c
}

func newAttachmentLinkCmd() *cobra.Command {
	var comment string

	c := &cobra.Command{
		Use:   "link <workitem-id> <attachment-url>",
		Short: "Link an uploaded attachment to a work item",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			result, err := svc.LinkAttachmentToWorkItem(id, args[1], comment)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().StringVar(&comment, "comment", "", "Comment for the attachment")
	return c
}
