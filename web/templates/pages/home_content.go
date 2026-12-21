package pages

// homeProject is an independent project shown in the homepage work section.
type homeProject struct {
	ID        string
	Name      string
	Meta      string
	Summary   string
	Detail    string
	Href      string
	LinkLabel string
}

// homeContribution is a contribution to an existing open-source project.
type homeContribution struct {
	ID        string
	Name      string
	Meta      string
	Summary   string
	Detail    string
	LinkIntro string
	Links     []homeLink
}

// homeLink is a verified external link shown with a project.
type homeLink struct {
	Label string
	Href  string
}

// homePrinciple is one step in the engineering approach section.
type homePrinciple struct {
	Number      string
	Title       string
	Description string
}

// homeTechnologyGroup is a named group in the technologies section.
type homeTechnologyGroup struct {
	Name  string
	Items []string
}

// independentProjects returns the independent products and projects shown on
// the homepage. Keep descriptions and status grounded in verified facts.
func independentProjects() []homeProject {
	return []homeProject{
		{
			ID:        "project-paidink",
			Name:      "PaidInk",
			Meta:      "Independent product",
			Summary:   "An Africa-oriented publishing and reader monetization platform.",
			Detail:    "I own the backend application, covering APIs, MongoDB data workflows, Redis and BullMQ background processing, provider-agnostic advertising infrastructure, and reward allocation and payout workflows.",
			Href:      "https://paidink.app",
			LinkLabel: "Visit PaidInk",
		},
		{
			ID:        "project-plughub",
			Name:      "PlugHub",
			Meta:      "Independent infrastructure project / In development",
			Summary:   "A package-first backend infrastructure toolkit intended to reduce repetitive backend implementation work for developers and coding agents.",
			Detail:    "PlugHub is still in development. Its scope includes reusable backend capabilities, email and storage packages, factory-based service configuration, contract testing, and optional Backkit code generation.",
			Href:      "https://plughub.devs.li/",
			LinkLabel: "Visit project website",
		},
	}
}

// openSourceContributions returns contributions to existing projects, with
// only verified pull-request destinations.
func openSourceContributions() []homeContribution {
	return []homeContribution{
		{
			ID:        "project-yantra",
			Name:      "Yantra",
			Meta:      "Open-source contribution / Existing project",
			Summary:   "Contribution to an existing project's rooms system and data layer.",
			Detail:    "My contribution covered PostgreSQL schema changes, atomic RPC progression, idempotent upserts, row-level security, and dashboard and mastery data pipelines.",
			LinkIntro: "Merged pull requests:",
			Links: []homeLink{
				{Label: "PR #39", Href: "https://github.com/akyourowngames/Yantra/pull/39"},
				{Label: "PR #31", Href: "https://github.com/akyourowngames/Yantra/pull/31"},
			},
		},
		{
			ID:        "project-soter",
			Name:      "Soter",
			Meta:      "Open-source contribution / Existing project",
			Summary:   "Contribution to an existing project's Stellar/Soroban integration and testnet verification path.",
			Detail:    "My contribution covered transaction simulation and submission workflows, retry handling, a testnet integration harness, and CI improvements.",
			LinkIntro: "Merged pull request:",
			Links: []homeLink{
				{Label: "PR #507", Href: "https://github.com/Pulsefy/Soter/pull/507"},
			},
		},
	}
}

// engineeringPrinciples describes the current engineering approach without
// claiming that every earlier project followed this exact sequence.
func engineeringPrinciples() []homePrinciple {
	return []homePrinciple{
		{
			Number:      "01",
			Title:       "Problem specifications and constraints",
			Description: "Understand the problem, requirements, assumptions, and constraints before choosing an implementation.",
		},
		{
			Number:      "02",
			Title:       "Architecture and data flow",
			Description: "Map system boundaries, component responsibilities, data movement, and failure paths.",
		},
		{
			Number:      "03",
			Title:       "Iterative implementation",
			Description: "Break work into reviewable changes, keep meaningful Git history, and avoid unnecessarily large changes.",
		},
		{
			Number:      "04",
			Title:       "Automated verification",
			Description: "Use tests, integration checks, and benchmarks where appropriate to verify behaviour.",
		},
		{
			Number:      "05",
			Title:       "Engineering trade-offs",
			Description: "Explain why an approach was chosen, including the alternatives and limitations considered.",
		},
	}
}

// technologyGroups lists the technologies and practices that are genuinely
// part of the author's working experience, grouped for readability.
func technologyGroups() []homeTechnologyGroup {
	return []homeTechnologyGroup{
		{Name: "Languages", Items: []string{"Go", "JavaScript", "TypeScript"}},
		{Name: "Backend", Items: []string{"Node.js", "Fastify", "Express", "Chi", "REST APIs"}},
		{Name: "Data and infrastructure", Items: []string{"PostgreSQL", "MongoDB", "Redis", "Docker", "Linux"}},
		{Name: "Engineering practices", Items: []string{"Git", "Automated testing", "CI/CD", "API design", "System architecture"}},
	}
}
