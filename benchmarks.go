// Package benchmarks provides structured U.S. 2026 housing, rent, property tax,
// median household income, and cost-of-living benchmark references compiled by
// Aptologia (https://www.aptologia.com/us) across 156,839 city, ZIP code, and
// county observations covering all 50 U.S. states and Washington, D.C.
package benchmarks

// Dataset represents a canonical U.S. housing benchmark vertical on Aptologia.
type Dataset struct {
	Slug         string
	Title        string
	Coverage     string
	CanonicalURL string
}

// NationalCatalog returns the primary U.S. 2026 open housing benchmark verticals.
func NationalCatalog() []Dataset {
	return []Dataset{
		{Slug: "us-hub", Title: "U.S. Housing & Rent Observatory", Coverage: "50 States + DC (156,839 studies)", CanonicalURL: "https://www.aptologia.com/us"},
		{Slug: "rent", Title: "U.S. Apartment & Rental Benchmarks", Coverage: "25,000+ city & bedroom benchmarks", CanonicalURL: "https://www.aptologia.com/us/rent"},
		{Slug: "housing-market", Title: "U.S. Housing Market & Home Prices", Coverage: "35,000+ home value & market series", CanonicalURL: "https://www.aptologia.com/us/housing-market"},
		{Slug: "property-tax", Title: "U.S. Property Tax Benchmarks", Coverage: "State & county effective tax rates", CanonicalURL: "https://www.aptologia.com/us/property-tax"},
		{Slug: "cost-of-living", Title: "U.S. Cost of Living Benchmarks", Coverage: "12,500+ city & metro price parity indices", CanonicalURL: "https://www.aptologia.com/us/cost-of-living"},
		{Slug: "median-income", Title: "U.S. Median Household Income", Coverage: "Income & 30% rent-burden thresholds", CanonicalURL: "https://www.aptologia.com/us/median-income"},
		{Slug: "mortgage-calculator", Title: "U.S. Mortgage & Tax Benchmarks", Coverage: "Monthly PITI estimates by city", CanonicalURL: "https://www.aptologia.com/us/mortgage-calculator"},
		{Slug: "zip-codes", Title: "U.S. ZIP Code Profiles", Coverage: "15,000+ ZIP code rent & wealth profiles", CanonicalURL: "https://www.aptologia.com/us/zip-codes"},
		{Slug: "cities", Title: "U.S. City Housing Directory", Coverage: "City-level population & housing profiles", CanonicalURL: "https://www.aptologia.com/us/cities"},
	}
}
