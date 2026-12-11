package igamingtools_test

import (
	"context"
	"fmt"
	"log"
	"os"

	igamingtools "github.com/igamingtools/igaming-tools-go"
)

func Example() {
	client := igamingtools.NewClient(os.Getenv("IGT_API_KEY"))
	ctx := context.Background()

	params := &igamingtools.SlotSearchParams{Search: "bass", RTPMin: igamingtools.Float(96), PageSize: 20}
	for {
		page, err := client.SearchSlots(ctx, params)
		if err != nil {
			log.Fatal(err)
		}
		for _, s := range page.Results {
			fmt.Println(s.Slug, s.Name, s.Provider.Name, s.RTPDefault)
		}
		if page.NextCursor == "" {
			break
		}
		params.Cursor = page.NextCursor // same filters, next page
	}
}

func ExampleClient_GetSlot() {
	client := igamingtools.NewClient(os.Getenv("IGT_API_KEY"))
	slot, err := client.GetSlot(context.Background(), "big-bass-bonanza")
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range slot.Data.RTPVariants {
		fmt.Println(v.Variant, v.RTP)
	}
}
