package cmd

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var categories = []struct {
	Emoji string
	Name  string
	Subs  []string
}{
	{"🔒", "Security & Locksmith", []string{"Locksmith", "SecurityGuards", "securitysystems", "lockpicking"}},
	{"⚰️", "Funeral & Death Care", []string{"funeral", "morticians", "cemeterypreservation", "ThanksIHateIt"}},
	{"🐝", "Agriculture & Farming", []string{"beekeeping", "farming", "ranching", "Aquaculture", "Permaculture"}},
	{"🎪", "Events & Weddings", []string{"EventPlanning", "weddingplanning", "catering", "weddingphotography", "weddingvideography"}},
	{"🧹", "Cleaning & Maintenance", []string{"CleaningService", "janitorial", "pressurewashing", "ApplianceRepair"}},
	{"🌳", "Tree & Landscape", []string{"arborists", "TreeService", "landscaping", "lawncare"}},
	{"🔌", "Trades (Electrical/HVAC/Plumbing)", []string{"Electricians", "solar", "HVAC", "Plumbing", "Refrigeration"}},
	{"🚗", "Auto Services", []string{"AutoDetailing", "MechanicAdvice", "AutoMechanic", "Cartalk"}},
	{"🏥", "Healthcare Niche", []string{"VetTech", "optometry", "Chiropractor", "SpeechPathology", "OccupationalTherapy", "Dentistry"}},
	{"📸", "Photography & Media", []string{"weddingphotography", "RealEstatePhotography", "videography", "Filmmakers"}},
	{"🎵", "Audio & Live Sound", []string{"livesound", "commercialav", "musicproduction", "podcasting"}},
	{"🏗️", "Construction & Survey", []string{"Surveying", "Construction", "BlueCollarWomen", "Carpentry"}},
	{"🏠", "Property & Rental", []string{"PropertyManagement", "Landlord", "AirBnB", "RealEstateAgent"}},
	{"💇", "Beauty & Grooming", []string{"hairstylist", "Barber", "Esthetics", "NailTech", "MakeupArtists"}},
	{"🐾", "Pet Services", []string{"doggrooming", "petgrooming", "DogDaycare", "dogtraining", "VetTech"}},
	{"🧵", "Craft Business", []string{"sewingbusiness", "Embroidery", "cakedecorating", "quilting", "knitting"}},
	{"📦", "Reselling & Flipping", []string{"Flipping", "poshmark", "mercari", "AmazonSeller", "Etsy"}},
	{"🍺", "Beverage Production", []string{"TheBrewery", "distilling", "winemaking", "Homebrewing", "barista"}},
	{"🍸", "Bars & Restaurants", []string{"bartenders", "restaurateur", "BarOwners", "KitchenConfidential", "foodtrucks"}},
	{"📚", "Education & Tutoring", []string{"Teachers", "Tutors", "homeschool", "ECEProfessionals", "instructionaldesign"}},
	{"⚖️", "Legal", []string{"paralegal", "legaltech", "Lawyers", "LawFirm"}},
	{"💊", "Pharmacy & Dietetics", []string{"pharmacy", "dietetics", "Bookkeeping", "Insurance"}},
	{"🏋️", "Fitness & Wellness", []string{"personaltraining", "yoga", "pilates", "CrossFit", "massage"}},
	{"💉", "Tattoo & Body Art", []string{"TattooArtists", "tattoo", "piercing"}},
	{"🔧", "Handyman & Field Service", []string{"Handyman", "pestcontrol", "NotaryPublic", "Truckers", "moving"}},
}

var suggestCmd = &cobra.Command{
	Use:   "suggest",
	Short: "Browse suggested niche subreddits by category",
	Run: func(cmd *cobra.Command, args []string) {
		header := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFE66D")).
			Render("📋 Suggested Niche Subreddits")

		fmt.Println(header)
		fmt.Println()

		catStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4ECDC4"))
		subStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#95E1D3"))

		for _, cat := range categories {
			fmt.Printf("  %s %s\n", cat.Emoji, catStyle.Render(cat.Name))
			subs := make([]string, len(cat.Subs))
			for i, s := range cat.Subs {
				subs[i] = "r/" + s
			}
			fmt.Printf("     %s\n\n", subStyle.Render(joinSubs(subs)))
		}

		tip := lipgloss.NewStyle().Foreground(lipgloss.Color("#666")).Render(
			"Usage: reddit-scanner scan r/bartenders r/HVAC --pain-only --comments",
		)
		fmt.Println(tip)
	},
}

func joinSubs(subs []string) string {
	result := ""
	for i, s := range subs {
		if i > 0 {
			result += "  "
		}
		result += s
	}
	return result
}

func init() {
	rootCmd.AddCommand(suggestCmd)
}
