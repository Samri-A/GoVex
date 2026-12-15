package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// CommunityBand and contributor/CTA cards on the home page.
var (
	CommunityBand = styles.Style{
		Display:             "grid",
		Gap:                 "20px",
		Margin:              "32px 0 0",
		GridTemplateColumns: "minmax(0, 1fr)",
		Lg:                  &styles.Style{GridTemplateColumns: "minmax(0, 1.35fr) minmax(0, 1fr)", Gap: "24px"},
	}

	ContribCard = styles.Style{
		Radius:         "16px",
		Padding:        "24px 28px",
		Display:        "flex",
		FlexDirection:  "column",
		JustifyContent: "space-between",
		Gap:            "18px",
		Bg:             "var(--card)",
		Border:         "1px solid var(--rule)",
		Shadow:         "0 10px 30px rgba(11, 17, 32, .05)",
	}

	ContribTitle = styles.Style{
		Margin:        "0",
		Color:         "var(--ink)",
		FontFamily:    "var(--display)",
		FontWeight:    "800",
		FontSize:      "22px",
		LineHeight:    "28px",
		LetterSpacing: "-.02em",
	}

	ContribSubtitle = styles.Style{
		Margin:     "4px 0 0",
		Color:      "var(--mute)",
		FontSize:   "15px",
		LineHeight: "22px",
	}

	ContribList = styles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "8px",
	}

	ContribAvatar = styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "42px",
		Height:         "42px",
		Radius:         "999px",
		Border:         "2px solid var(--bg)",
		Shadow:         "0 2px 8px rgba(11, 17, 32, .12)",
		Overflow:       "hidden",
		Transition:     "transform .14s ease, border-color .14s ease",
		Hover:          &styles.Style{Transform: "translateY(-2px)", Border: "2px solid var(--blue)"},
	}

	ContribAvatarImg = styles.Style{
		Display:   "block",
		Width:     "100%",
		Height:    "100%",
		ObjectFit: "cover",
	}

	ContribMore = ContribAvatar.Merge(styles.Style{
		Bg:             "var(--pick)",
		Color:          "var(--link)",
		FontFamily:     "var(--display)",
		FontWeight:     "800",
		FontSize:       "20px",
		LineHeight:     "1",
		TextDecoration: "none",
	})

	ContribCTA = styles.Style{
		Radius:         "16px",
		Padding:        "24px 28px",
		Display:        "flex",
		FlexDirection:  "column",
		JustifyContent: "space-between",
		Gap:            "18px",
		Bg:             "linear-gradient(135deg, #0057ff 0%, #0095ff 100%)",
		Color:          white,
		Shadow:         "0 12px 32px rgba(0, 87, 255, .22)",
	}

	ContribCTATitle = ContribTitle.Merge(styles.Style{Color: white})

	ContribCTAText = styles.Style{
		Margin:     "0",
		Color:      "rgba(255, 255, 255, .9)",
		FontSize:   "15px",
		LineHeight: "22px",
	}

	ContribCTABtn = styles.Style{
		Width:  "fit-content",
		Bg:     white,
		Border: "1.5px solid #ffffff",
		Color:  "#0047d1",
		Hover:  &styles.Style{Bg: "#eef4ff", Border: "1.5px solid #eef4ff"},
	}
)
