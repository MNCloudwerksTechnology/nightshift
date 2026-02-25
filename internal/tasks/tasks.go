// Package tasks defines task structures and loading from various sources.
// Tasks can come from GitHub issues, local files, or inline definitions.
package tasks

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

// CostTier represents the estimated token cost for a task.
type CostTier int

const (
	CostLow      CostTier = iota // 10-50k tokens
	CostMedium                   // 50-150k tokens
	CostHigh                     // 150-500k tokens
	CostVeryHigh                 // 500k+ tokens
)

// String returns a human-readable label for the cost tier.
func (c CostTier) String() string {
	switch c {
	case CostLow:
		return "Low (10-50k)"
	case CostMedium:
		return "Medium (50-150k)"
	case CostHigh:
		return "High (150-500k)"
	case CostVeryHigh:
		return "Very High (500k+)"
	default:
		return "Unknown"
	}
}

// TokenRange returns the min and max estimated tokens for this tier.
func (c CostTier) TokenRange() (min, max int) {
	switch c {
	case CostLow:
		return 10_000, 50_000
	case CostMedium:
		return 50_000, 150_000
	case CostHigh:
		return 150_000, 500_000
	case CostVeryHigh:
		return 500_000, 1_000_000 // Upper bound is approximate
	default:
		return 0, 0
	}
}

// RiskLevel represents the risk associated with a task.
type RiskLevel int

const (
	RiskLow RiskLevel = iota
	RiskMedium
	RiskHigh
)

// String returns a human-readable label for the risk level.
func (r RiskLevel) String() string {
	switch r {
	case RiskLow:
		return "Low"
	case RiskMedium:
		return "Medium"
	case RiskHigh:
		return "High"
	default:
		return "Unknown"
	}
}

// TaskCategory represents the type of output a task produces.
type TaskCategory int

const (
	// CategoryPR - "It's done - here's the PR"
	// Fully formed, review-ready artifacts.
	CategoryPR TaskCategory = iota

	// CategoryAnalysis - "Here's what I found"
	// Completed analysis with conclusions, no code touched.
	CategoryAnalysis

	// CategoryOptions - "Here are options - what do you want to do?"
	// Surfaces judgment calls, tradeoffs, design forks.
	CategoryOptions

	// CategorySafe - "I tried it safely"
	// Required execution/simulation but left no lasting side effects.
	CategorySafe

	// CategoryMap - "Here's the map"
	// Pure context laid out cleanly.
	CategoryMap

	// CategoryEmergency - "For when things go sideways"
	// Artifacts you hope to never need.
	CategoryEmergency
)

// String returns a human-readable description of the task category.
func (c TaskCategory) String() string {
	switch c {
	case CategoryPR:
		return "It's done - here's the PR"
	case CategoryAnalysis:
		return "Here's what I found"
	case CategoryOptions:
		return "Here are options"
	case CategorySafe:
		return "I tried it safely"
	case CategoryMap:
		return "Here's the map"
	case CategoryEmergency:
		return "For when things go sideways"
	default:
		return "Unknown"
	}
}

// TaskType represents a specific type of task.
type TaskType string

// Category 1: "It's done - here's the PR"
const (
	TaskLintFix           TaskType = "lint-fix"
	TaskBugFinder         TaskType = "bug-finder"
	TaskAutoDRY           TaskType = "auto-dry"
	TaskSkillGroom        TaskType = "skill-groom"
	TaskAPIContractVerify TaskType = "api-contract-verify"
	TaskBackwardCompat    TaskType = "backward-compat"
	TaskBuildOptimize     TaskType = "build-optimize"
	TaskDocsBackfill      TaskType = "docs-backfill"
	TaskCommitNormalize   TaskType = "commit-normalize"
	TaskChangelogSynth    TaskType = "changelog-synth"
	TaskReleaseNotes      TaskType = "release-notes"
	TaskADRDraft          TaskType = "adr-draft"
	TaskTDReview          TaskType = "td-review"
)

// Category 2: "Here's what I found"
const (
	TaskDocDrift        TaskType = "doc-drift"
	TaskSemanticDiff    TaskType = "semantic-diff"
	TaskDeadCode        TaskType = "dead-code"
	TaskDependencyRisk  TaskType = "dependency-risk"
	TaskTestGap         TaskType = "test-gap"
	TaskTestFlakiness   TaskType = "test-flakiness"
	TaskLoggingAudit    TaskType = "logging-audit"
	TaskMetricsCoverage TaskType = "metrics-coverage"
	TaskPerfRegression  TaskType = "perf-regression"
	TaskCostAttribution TaskType = "cost-attribution"
	TaskSecurityFootgun TaskType = "security-footgun"
	TaskPIIScanner      TaskType = "pii-scanner"
	TaskPrivacyPolicy   TaskType = "privacy-policy"
	TaskSchemaEvolution TaskType = "schema-evolution"
	TaskEventTaxonomy   TaskType = "event-taxonomy"
	TaskRoadmapEntropy  TaskType = "roadmap-entropy"
	TaskBusFactor       TaskType = "bus-factor"
	TaskKnowledgeSilo   TaskType = "knowledge-silo"
)

// Category 3: "Here are options"
const (
	TaskGroomer           TaskType = "task-groomer"
	TaskGuideImprover     TaskType = "guide-improver"
	TaskIdeaGenerator     TaskType = "idea-generator"
	TaskTechDebtClassify  TaskType = "tech-debt-classify"
	TaskWhyAnnotator      TaskType = "why-annotator"
	TaskEdgeCaseEnum      TaskType = "edge-case-enum"
	TaskErrorMsgImprove   TaskType = "error-msg-improve"
	TaskSLOSuggester      TaskType = "slo-suggester"
	TaskUXCopySharpener   TaskType = "ux-copy-sharpener"
	TaskA11yLint          TaskType = "a11y-lint"
	TaskServiceAdvisor    TaskType = "service-advisor"
	TaskOwnershipBoundary TaskType = "ownership-boundary"
	TaskOncallEstimator   TaskType = "oncall-estimator"
)

// Category 4: "I tried it safely"
const (
	TaskMigrationRehearsal TaskType = "migration-rehearsal"
	TaskContractFuzzer     TaskType = "contract-fuzzer"
	TaskGoldenPath         TaskType = "golden-path"
	TaskPerfProfile        TaskType = "perf-profile"
	TaskAllocationProfile  TaskType = "allocation-profile"
)

// Category 5: "Here's the map"
const (
	TaskVisibilityInstrument TaskType = "visibility-instrument"
	TaskRepoTopology         TaskType = "repo-topology"
	TaskPermissionsMapper    TaskType = "permissions-mapper"
	TaskDataLifecycle        TaskType = "data-lifecycle"
	TaskFeatureFlagMonitor   TaskType = "feature-flag-monitor"
	TaskCISignalNoise        TaskType = "ci-signal-noise"
	TaskHistoricalContext    TaskType = "historical-context"
)

// Category 6: "For when things go sideways"
const (
	TaskRunbookGen    TaskType = "runbook-gen"
	TaskRollbackPlan  TaskType = "rollback-plan"
	TaskPostmortemGen TaskType = "postmortem-gen"
)

// TaskDefinition describes a built-in task type.
type TaskDefinition struct {
	Type                 TaskType
	Category             TaskCategory
	Name                 string
	Description          string
	Scope                string
	DetailedInstructions string
	AcceptanceCriteria   string
	CostTier             CostTier
	RiskLevel            RiskLevel
	DefaultInterval      time.Duration
	DisabledByDefault    bool // Requires explicit opt-in via tasks.enabled
}

// DefaultIntervalForCategory returns the default re-run interval for a task category.
func DefaultIntervalForCategory(cat TaskCategory) time.Duration {
	switch cat {
	case CategoryPR:
		return 168 * time.Hour // 7 days
	case CategoryAnalysis:
		return 72 * time.Hour // 3 days
	case CategoryOptions:
		return 168 * time.Hour // 7 days
	case CategorySafe:
		return 336 * time.Hour // 14 days
	case CategoryMap:
		return 168 * time.Hour // 7 days
	case CategoryEmergency:
		return 720 * time.Hour // 30 days
	default:
		return 168 * time.Hour // 7 days
	}
}

// EstimatedTokens returns the token range for this task definition.
func (d TaskDefinition) EstimatedTokens() (min, max int) {
	return d.CostTier.TokenRange()
}

// customTypes tracks which task types were registered via RegisterCustom.
var customTypes = map[TaskType]bool{}

// registry holds all built-in task definitions.
var registry = map[TaskType]TaskDefinition{
	// Category 1: "It's done - here's the PR"
	TaskLintFix: {
		Type:        TaskLintFix,
		Category:    CategoryPR,
		Name:        "Linter Fixes",
		Description: "Automatically identify and fix linting errors and style issues across the codebase",
		Scope:       "Code Quality Improvement - Automated Code Fixing",
		DetailedInstructions: `1. Scan the entire codebase or modified files for linting violations and style issues
   2. Apply automated fixes where possible using configured linters/tools
   3. For non-auto-fixable issues, generate detailed reports with specific recommendations
   4. Ensure fixes maintain existing functionality and code behavior
   5. Log all changes made and violations detected
   6. Update any configuration files if needed to align with current linting standards

   For each identified issue:
   - Analyze root cause and severity
   - Apply appropriate automated fix when available
   - Document manual fixes required with clear steps
   - Verify that fixes don't introduce new issues`,
		AcceptanceCriteria: `✓ All auto-fixable linting errors are resolved
✓ No functional changes or regressions introduced
✓ Manual fixes documented with clear instructions
✓ Linting configuration is consistent and up-to-date
✓ Generated report includes comprehensive list of issues and resolutions
✓ Code quality metrics show improvement after execution`,
		CostTier:        CostLow,
		RiskLevel:       RiskLow,
		DefaultInterval: 24 * time.Hour,
	},
	TaskBugFinder: {
		Type:        TaskBugFinder,
		Category:    CategoryPR,
		Name:        "Bug Finder & Fixer",
		Description: "Systematically identify and resolve potential bugs in code through automated analysis and manual review",
		Scope:       "Software Quality Assurance - Proactive Bug Detection and Resolution",
		DetailedInstructions: `1. Perform comprehensive static code analysis to identify potential bug patterns, edge cases, and error conditions
   2. Execute automated test suites to surface runtime issues and regressions
   3. Analyze recently modified code for common anti-patterns, race conditions, memory leaks, and logical errors
   4. Review code complexity metrics and identify areas prone to bugs
   5. Create detailed bug reports with reproduction steps, impact assessment, and severity classification
   6. Implement automated fixes for known patterns (e.g., null pointer checks, resource cleanup)
   7. For complex bugs requiring human judgment, create actionable tickets with clear reproduction instructions
   8. Validate all fixes through regression testing and ensure no new issues are introduced
   9. Maintain bug tracking logs and update severity classifications based on real-world impact

   Critical focus areas:
   - Memory management issues
   - Concurrency and threading problems
   - Input validation and sanitization
   - Error handling and recovery mechanisms
   - Resource leak detection
   - Security vulnerability identification`,
		AcceptanceCriteria: `✓ Comprehensive bug analysis covering all code changes and modifications
✓ Automated fixes applied for known, reproducible patterns
✓ Manual bug reports created with clear reproduction steps and impact assessment
✓ All fixes validated through appropriate testing methods
✓ No regressions introduced in existing functionality
✓ Bug tracking system updated with accurate severity levels and resolution status
✓ Technical debt related to identified bugs properly categorized and prioritized`,
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 72 * time.Hour,
	},
	TaskAutoDRY: {
		Type:        TaskAutoDRY,
		Category:    CategoryPR,
		Name:        "Auto DRY Refactoring",
		Description: "Automatically identify and refactor duplicate code patterns to improve maintainability and reduce technical debt",
		Scope:       "Code Quality Improvement - Technical Debt Reduction",
		DetailedInstructions: `1. Scan codebase for duplicated logic, functions, classes, and code blocks exceeding minimum threshold (typically 3+ lines)
   2. Identify common patterns and extract them into reusable components, functions, or modules
   3. Analyze dependencies and relationships between duplicated code segments to ensure proper refactoring
   4. Apply automated refactoring techniques to replace duplicates with calls to extracted components
   5. Maintain backward compatibility and ensure all existing interfaces remain intact
   6. Update documentation and comments to reflect new refactored structures
   7. Verify that extracted components are well-tested and maintain expected behavior
   8. Generate detailed reports of all refactored code including before/after comparisons
   9. Flag complex cases requiring manual intervention for review and approval

   Refactoring considerations:
   - Preserve existing API contracts and behavioral expectations
   - Ensure extracted components are appropriately parameterized
   - Maintain performance characteristics of original implementations
   - Consider code readability and maintainability improvements
   - Document rationale for refactoring decisions`,
		AcceptanceCriteria: `✓ All significant duplicate code patterns identified and refactored
✓ Extracted components properly tested and verified
✓ Backward compatibility maintained for all public APIs
✓ No functional changes or regressions introduced
✓ Documentation updated to reflect new code structure
✓ Technical debt reduction quantified and reported
✓ Refactored code maintains or improves readability and maintainability
✓ Generated reports include comprehensive before/after analysis and impact assessment`,
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 168 * time.Hour,
	},
	TaskSkillGroom: {
		Type:        TaskSkillGroom,
		Category:    CategoryPR,
		Name:        "Skill Grooming",
		Description: `Comprehensive audit and maintenance of project-local agent skills to ensure alignment with current codebase and specifications`,
		Scope:       "Agent System Maintenance - Skill Inventory Management and Validation",
		DetailedInstructions: `1. Parse and analyze README.md as primary source for project context, architecture, and workflow definitions
   2. Fetch and process https://agentskills.io/llms.txt as master index for agent skills documentation
   3. Inspect .claude/skills, .codex/skills and .opencode/skills directories for SKILL.md files
   4. Validate frontmatter metadata against established specification requirements
   5. Verify skill naming conventions and file path references comply with project standards
   6. Identify and catalog stale or outdated skill references, missing dependencies, or broken links
   7. Audit skill functionality against current codebase capabilities and API endpoints
   8. Apply safe, automated updates to skills that can be modified without risk
   9. Create detailed follow-up tasks for any uncertain or complex modifications requiring manual review
   10. Maintain version consistency and dependency resolution across all skill definitions
   11. Generate comprehensive inventory report of all skills, their status, and maintenance requirements

   Validation criteria:
   - Frontmatter syntax and required fields compliance
   - File path and reference integrity
   - Skill functionality alignment with current system state
   - Documentation completeness and accuracy
   - Naming convention adherence across all skills`,
		AcceptanceCriteria: `✓ Complete inventory of all project-local agent skills generated and documented
✓ All skills validated against current codebase capabilities and specifications
✓ Stale references and outdated configurations identified and addressed
✓ Safe updates applied without introducing breaking changes
✓ Uncertain or complex modifications properly flagged with detailed follow-up tasks
✓ Skill documentation remains accurate and complete
✓ Version consistency maintained across all skill definitions
✓ Generated report includes comprehensive status assessment and maintenance recommendations`,
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 168 * time.Hour,
	},
	TaskAPIContractVerify: {
		Type:        TaskAPIContractVerify,
		Category:    CategoryPR,
		Name:        "API Contract Verification",
		Description: "Comprehensive verification that API contracts accurately reflect implementation and vice versa",
		Scope:       "API Quality Assurance - Contract Compliance and Validation",
		DetailedInstructions: `1. Extract and parse all defined API contracts (OpenAPI/Swagger, GraphQL schemas, etc.) from project documentation
   2. Retrieve current API implementation endpoints, methods, parameters, and response structures
   3. Perform systematic comparison between contract definitions and actual implementation behavior
   4. Identify mismatches in endpoint paths, HTTP methods, request/response formats, status codes, and data types
   5. Validate that all documented endpoints are actually implemented and accessible
   6. Check that all implemented endpoints are properly documented in contracts
   7. Verify parameter constraints, validation rules, and security requirements match between contract and implementation
   8. Test actual API responses against contract specifications to ensure compliance
   9. Generate detailed discrepancy reports highlighting both minor inconsistencies and critical mismatches
   10. Prioritize findings by impact level and create actionable remediation tasks
   11. Update contract documentation where implementation changes are detected and approved

   Verification scope:
   - Endpoint coverage and routing accuracy
   - Data schema compliance and validation
   - Parameter and header specification consistency
   - Response code and message alignment
   - Security and authentication requirement enforcement
   - Rate limiting and pagination specifications`,
		AcceptanceCriteria: `✓ Complete mapping between API contracts and actual implementations established
✓ All contractual obligations verified against implementation behavior
✓ Critical mismatches identified and documented with severity classification
✓ Minor inconsistencies logged for future refinement
✓ Implementation gaps and undocumented features properly flagged
✓ Contract documentation updated to reflect current implementation state
✓ Generated verification report includes comprehensive comparison matrix and action items
✓ No breaking changes introduced during verification process`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskBackwardCompat: {
		Type:        TaskBackwardCompat,
		Category:    CategoryPR,
		Name:        "Backward-Compatibility Checks",
		Description: "Systematic evaluation and validation of backward compatibility across API endpoints, libraries, and interfaces",
		Scope:       "Release Quality Assurance - Compatibility Impact Assessment",
		DetailedInstructions: `1. Analyze current codebase changes for potential breaking changes to public APIs, libraries, or interfaces
   2. Review version history and release notes to understand compatibility expectations
   3. Identify all public-facing contracts, endpoints, data structures, and method signatures
   4. Compare current implementation against previous versions to detect breaking changes
   5. Test existing client integrations and third-party dependencies for compatibility
   6. Evaluate parameter changes, return type modifications, and removed functionality
   7. Assess impact on different consumer types (web clients, mobile apps, backend services, CLI tools)
   8. Validate that deprecated features are properly marked and provide migration paths
   9. Create compatibility matrices documenting supported versions and migration requirements
   10. Generate detailed reports categorizing changes by compatibility impact level
   11. Recommend and implement compatibility layers or deprecation strategies where needed

   Compatibility assessment areas:
   - API endpoint signatures and behavior changes
   - Data format and serialization compatibility
   - Library function parameter and return value modifications
   - Configuration file format changes
   - Database schema evolution and migration requirements
   - Client SDK interface consistency
   - Command-line interface backward compatibility`,
		AcceptanceCriteria: `✓ Comprehensive analysis of all potential breaking changes identified and documented
✓ Clear categorization of changes by compatibility impact (breaking/non-breaking)
✓ Detailed compatibility matrix showing supported versions and migration paths
✓ Existing client integrations verified for continued functionality
✓ Deprecated features properly marked with clear migration guidance
✓ Compatibility layer recommendations provided where appropriate
✓ Generated report includes actionable items for maintaining backward compatibility
✓ No unintended breaking changes introduced during the compatibility check process`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskBuildOptimize: {
		Type:        TaskBuildOptimize,
		Category:    CategoryPR,
		Name:        "Build Time Optimization",
		Description: "Comprehensive analysis and optimization of build configurations to reduce build times and improve efficiency",
		Scope:       "Build System Performance - CI/CD Pipeline Optimization",
		DetailedInstructions: `1. Analyze current build process to identify bottlenecks, redundant operations, and inefficiencies
   2. Profile build times across different stages (compile, test, package, deploy) to pinpoint slowest operations
   3. Review dependency management and identify opportunities for caching, parallelization, or elimination of unnecessary dependencies
   4. Examine test suite organization and identify opportunities for parallel execution, selective testing, or test isolation
   5. Analyze build cache effectiveness and implement or optimize caching strategies for repeated operations
   6. Review build scripts and configuration files for optimization opportunities (e.g., parallel compilation flags, incremental builds)
   7. Evaluate artifact generation and packaging processes for efficiency improvements
   8. Implement incremental build strategies where applicable to reduce rebuild times for small changes
   9. Configure build parallelization across multiple CPU cores or distributed build systems
   10. Establish baseline performance metrics and continuously monitor build times post-optimization
   11. Document all changes made and their impact on build performance

   Optimization focus areas:
   - Compilation time reduction through parallelization and caching
   - Test execution optimization and parallelization
   - Dependency resolution and download optimization
   - Artifact generation and packaging efficiency
   - Build cache utilization and management
   - Resource allocation and parallel processing configuration`,
		AcceptanceCriteria: `✓ Comprehensive build process analysis completed with identified bottlenecks documented
✓ Implementable optimization strategies applied and validated
✓ Measurable reduction in build times achieved (minimum 15% improvement target)
✓ No regression in build reliability or correctness
✓ Build cache effectiveness improved and properly configured
✓ Parallelization and incremental build features properly implemented
✓ Performance baseline established and monitoring system in place
✓ Documentation provided for all optimization changes and their impact`,
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 168 * time.Hour,
	},
	TaskDocsBackfill: {
		Type:        TaskDocsBackfill,
		Category:    CategoryPR,
		Name:        "Documentation Backfiller",
		Description: "Automatically generate and populate missing documentation for code, APIs, and system components",
		Scope:       "Technical Documentation - Content Gap Identification and Creation",
		DetailedInstructions: `1. Scan codebase to identify missing documentation for functions, classes, methods, APIs, and system components
   2. Analyze existing documentation structure and identify gaps in coverage
   3. Generate automated documentation based on code annotations, type information, and usage patterns
   4. Create missing API documentation, code comments, and inline documentation
   5. Populate user guides, installation instructions, and setup documentation where missing
   6. Ensure generated documentation follows project's existing style guidelines and formatting standards
   7. Cross-reference generated content with existing documentation to avoid duplication
   8. Validate that generated documentation accurately reflects code behavior and functionality
   9. Create templates and examples for common documentation patterns that are frequently missing
   10. Establish documentation coverage metrics and track progress over time
   11. Flag complex or ambiguous areas requiring manual documentation creation

   Documentation generation priorities:
   - API endpoint documentation with parameters, responses, and examples
   - Function and method signatures with clear descriptions and usage examples
   - Configuration options and environment variable explanations
   - Installation and setup procedures
   - Troubleshooting guides and common issue resolutions
   - Architecture diagrams and system overview documentation`,
		AcceptanceCriteria: `✓ Comprehensive inventory of missing documentation identified and prioritized
✓ Automated documentation generation completed for identified gaps
✓ Generated documentation maintains consistency with existing style and format
✓ All generated content accurately reflects current code behavior and functionality
✓ Documentation coverage improved to meet project standards and requirements
✓ Missing user guides, setup instructions, and API documentation populated
✓ Generated documentation includes appropriate examples and usage scenarios
✓ Documentation quality meets project standards for clarity and completeness
✓ Tracking system updated with documentation coverage metrics and progress indicators`,
		CostTier:        CostLow,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskCommitNormalize: {
		Type:        TaskCommitNormalize,
		Category:    CategoryPR,
		Name:        "Commit Message Normalizer",
		Description: "Enforce standardized commit message format across all repository commits",
		Scope:       "Version Control Process - Commit Message Governance and Standardization",
		DetailedInstructions: `1. Analyze existing commit history to identify current message format variations and inconsistencies
   2. Apply predefined commit message template standards (e.g., Conventional Commits, Angular-style, or project-specific format)
   3. Validate each commit message against established format rules and semantic conventions
   4. Automatically reformat or reject commits that don't meet standard requirements
   5. Provide clear feedback and examples for developers when commit messages fail validation
   6. Implement pre-commit hooks or CI validation to enforce format compliance
   7. Generate commit message templates and guidelines for team members
   8. Maintain a registry of valid commit types and scopes for consistent usage
   9. Monitor and report on commit message quality metrics across the repository
   10. Create automated tools to help developers craft compliant commit messages
   11. Document the rationale behind commit message standards and their benefits

   Format requirements:
   - Subject line length limit (typically 50 characters)
   - Proper separation of subject and body
   - Consistent use of imperative mood
   - Standardized commit types (feat, fix, docs, style, refactor, test, chore)
   - Scope specification when relevant
   - Reference to related issues or pull requests`,
		AcceptanceCriteria: `✓ All commit messages standardized according to established format guidelines
✓ Automated validation implemented to enforce commit message conventions
✓ Developers receive clear feedback and guidance for compliant messaging
✓ Commit history becomes consistent and searchable across the repository
✓ Generated commit message templates and documentation provided
✓ Quality metrics tracking commit message standards compliance
✓ No breaking changes to existing commit history or repository structure
✓ Team members have access to examples and guidelines for proper commit formatting`,
		CostTier:        CostLow,
		RiskLevel:       RiskLow,
		DefaultInterval: 24 * time.Hour,
	},
	TaskChangelogSynth: {
		Type:        TaskChangelogSynth,
		Category:    CategoryPR,
		Name:        "Changelog Synthesizer",
		Description: "Automatically generate comprehensive changelogs from commit history and release markers",
		Scope:       "Release Management - Automated Release Documentation Generation",
		DetailedInstructions: `1. Parse commit history to identify semantic changes and categorize them by type (features, fixes, enhancements, etc.)
   2. Extract relevant information from commit messages following standardized formats
   3. Group changes by component, feature area, or module for organized presentation
   4. Identify breaking changes, deprecations, and migration considerations
   5. Cross-reference commits with issue trackers or pull requests for additional context
   6. Apply semantic versioning principles to determine release impact and version bumps
   7. Generate structured changelog entries in standardized formats (Markdown, JSON, etc.)
   8. Include version numbers, release dates, and author information for each release
   9. Create summary sections highlighting major improvements, bug fixes, and known issues
   10. Validate generated changelogs against project release standards and documentation requirements
   11. Integrate with release automation workflows to automatically generate release notes

   Changelog content organization:
   - Version headers with release dates and version numbers
   - Categorized change sections (Breaking Changes, Features, Fixes, Performance, Documentation)
   - Migration guides for breaking changes
   - Author attribution and contribution recognition
   - Links to relevant issues, PRs, or documentation
   - Consistent formatting and style matching project standards`,
		AcceptanceCriteria: `✓ Comprehensive changelog generated from commit history with accurate semantic categorization
✓ All major releases properly versioned and dated with appropriate release notes
✓ Breaking changes, deprecations, and migration considerations clearly highlighted
✓ Changelogs formatted consistently with project documentation standards
✓ Generated content includes relevant context from commits and external references
✓ Release automation integration successfully implemented for automated changelog generation
✓ Changelog quality meets project standards for clarity, completeness, and usefulness
✓ No sensitive information or confidential details included in generated changelogs`,
		CostTier:        CostLow,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskReleaseNotes: {
		Type:        TaskReleaseNotes,
		Category:    CategoryPR,
		Name:        "Release Note Drafter",
		Description: "Create comprehensive release notes summarizing changes, improvements, and important updates for each release",
		Scope:       "Release Management - Strategic Communication and Documentation",
		DetailedInstructions: `1. Analyze recent changes, commits, and pull requests to identify key modifications and enhancements
   2. Categorize changes by impact level (critical, major, minor, trivial) and type (feature, fix, improvement, refactor)
   3. Identify breaking changes, deprecations, and migration requirements that need special attention
   4. Extract user-facing benefits and value propositions from technical changes
   5. Create narrative summaries that explain changes in terms meaningful to end users and stakeholders
   6. Include relevant technical details for developers while maintaining accessibility for broader audiences
   7. Structure release notes with clear sections for different audience segments (developers, product managers, end users)
   8. Add code examples, screenshots, or diagrams where helpful to illustrate key changes
   9. Cross-reference with existing documentation and provide links to relevant resources
   10. Validate release notes against project communication standards and brand guidelines
   11. Ensure all release notes include appropriate version information, release dates, and contributor acknowledgments

   Release note structure requirements:
   - Executive summary highlighting major accomplishments and value delivered
   - Technical highlights with detailed change descriptions
   - Breaking changes section with migration guidance
   - Known issues and limitations disclosure
   - Contributor recognition and community acknowledgments
   - Links to documentation, tutorials, and support resources`,
		AcceptanceCriteria: `✓ Comprehensive release notes generated that capture all significant changes and improvements
✓ Release notes organized by audience type and impact level
✓ Breaking changes and migration requirements clearly documented with actionable guidance
✓ User-facing benefits and value propositions effectively communicated
✓ Release notes maintain consistent style and tone aligned with project branding
✓ All technical details included while remaining accessible to diverse stakeholder groups
✓ Release notes contain proper version information, dates, and contributor credits
✓ Generated content meets project standards for clarity, completeness, and strategic communication`,
		CostTier:        CostLow,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskADRDraft: {
		Type:        TaskADRDraft,
		Category:    CategoryPR,
		Name:        "ADR Drafter",
		Description: "Create and maintain Architecture Decision Records to document significant architectural choices and their rationale",
		Scope:       "Architecture Governance - Decision Documentation and Knowledge Management",
		DetailedInstructions: `1. Monitor project development for significant architectural decisions that require formal documentation
   2. Identify opportunities where architectural trade-offs, technology choices, or design patterns need clarification
   3. Research and gather relevant context about the problem being solved, constraints, and alternatives considered
   4. Draft ADRs following established template structure (decision, context, options, decision, consequences)
   5. Ensure each ADR includes clear problem statement, proposed solution, and rationale for choice selection
   6. Document both successful decisions and lessons learned from failed approaches or rejected alternatives
   7. Cross-reference ADRs with related code changes, pull requests, and design documents
   8. Validate ADR content with team members and stakeholders for accuracy and completeness
   9. Update existing ADRs when circumstances change or new information becomes available
   10. Maintain ADR repository with consistent naming conventions and organizational structure
   11. Create templates and guidelines to assist team members in creating high-quality ADRs

   ADR content requirements:
   - Clear problem statement and context surrounding the decision
   - Exhaustive list of considered alternatives with pros/cons analysis
   - Detailed rationale for selected approach and decision criteria
   - Expected consequences and impacts on system architecture
   - Implementation plan and migration strategy where applicable
   - References to related documentation and external sources`,
		AcceptanceCriteria: `✓ Comprehensive ADRs created for significant architectural decisions with proper documentation structure
✓ All ADRs include complete problem context, alternative analysis, and decision rationale
✓ Architectural knowledge preserved and accessible for future team members and stakeholders
✓ ADR repository maintained with consistent formatting and organizational standards
✓ Decision-making process documented for transparency and auditability
✓ Lessons learned and failed experiments properly captured and shared
✓ ADRs linked to relevant code changes, design documents, and implementation details
✓ Team members have access to templates and guidelines for creating quality ADRs`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskTDReview: {
		Type:        TaskTDReview,
		Category:    CategoryPR,
		Name:        "TD Review Session",
		Description: `Conduct comprehensive review of task management backlog and prioritize actionable items through systematic analysis and execution`,
		Scope:       "Task Management - Work Prioritization and Execution Planning",
		DetailedInstructions: `1. Initialize td review session by retrieving and analyzing all open tasks and pending reviews
   2. Perform detailed assessment of each task to determine priority, complexity, and immediate actionability
   3. For tasks with obvious solutions or straightforward fixes, immediately create and execute td bug tasks with comprehensive problem descriptions and implementation plans
   4. Identify complex issues requiring deeper analysis and create detailed td tasks with thorough descriptions, acceptance criteria, and estimated effort
   5. Review all code changes for adequate test coverage and create td tasks to add missing test coverage where necessary
   6. Identify parallelizable tasks and coordinate subagent execution to maximize throughput
   7. Track progress of previously assigned bug fixes and close completed in-progress tasks
   8. Update task priorities and status based on current project needs and dependencies
   9. Maintain detailed logs of review decisions and actions taken for audit purposes
   10. Communicate task status and upcoming work to relevant stakeholders
   11. Schedule follow-up reviews for tasks that require additional analysis or extended timelines

   Review process workflow:
   - Immediate fix identification and execution
   - Complex issue categorization and planning
   - Test coverage gap analysis and remediation
   - Parallel processing coordination
   - Status tracking and closure management
   - Stakeholder communication and reporting`,
		AcceptanceCriteria: `✓ Comprehensive review of all open tasks and pending work completed within session timeframe
✓ Obvious fixes implemented and td bug tasks created with detailed problem descriptions
✓ Complex issues properly categorized and scheduled with appropriate task descriptions
✓ Test coverage gaps identified and addressed through new td tasks
✓ Parallel processing coordinated effectively to maximize productivity
✓ Previously assigned tasks properly tracked and closed upon completion
✓ Review session documentation maintained with clear decision rationale
✓ Stakeholder communication regarding task status and priorities completed`,
		CostTier:          CostHigh,
		RiskLevel:         RiskMedium,
		DefaultInterval:   72 * time.Hour,
		DisabledByDefault: true,
	},

	// Category 2: "Here's what I found"
	TaskDocDrift: {
		Type:        TaskDocDrift,
		Category:    CategoryAnalysis,
		Name:        "Doc Drift Detector",
		Description: "Systematically identify and report documentation that has drifted from code implementation",
		Scope:       "Documentation Quality - Accuracy and Consistency Monitoring",
		DetailedInstructions: `1. Compare current documentation against actual code implementation to identify discrepancies
   2. Analyze API documentation, function signatures, parameter descriptions, and return values for alignment
   3. Scan code comments, README files, and technical documentation for outdated information
   4. Identify missing documentation for recently added or modified code components
   5. Detect contradictory information between different documentation sources
   6. Monitor for deprecated features that are still referenced in documentation
   7. Validate that code examples in documentation actually work with current implementation
   8. Cross-reference configuration files, environment variables, and command-line options
   9. Generate detailed reports highlighting specific drift instances with before/after comparisons
   10. Categorize drift by severity (critical, high, medium, low) based on impact to users
   11. Track documentation coverage metrics and trends over time to identify systemic issues

   Drift detection criteria:
   - API signature mismatches between documentation and implementation
   - Parameter descriptions that don't match actual code behavior
   - Outdated code examples or deprecated methods still in documentation
   - Missing documentation for newly added features or functions
   - Contradictory information across different documentation sources
   - Configuration option descriptions that don't match actual behavior`,
		AcceptanceCriteria: `✓ Comprehensive documentation drift analysis completed across entire codebase
✓ All identified drift instances categorized by severity and impact level
✓ Detailed reports generated with specific examples of discrepancies and recommendations
✓ Critical drift issues properly prioritized for immediate attention
✓ Documentation coverage metrics tracked and trending toward improvement
✓ Automated detection system implemented to continuously monitor for new drift
✓ Generated reports include actionable items for documentation restoration
✓ No false positives or unnecessary alerts generated during drift detection`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskSemanticDiff: {
		Type:        TaskSemanticDiff,
		Category:    CategoryAnalysis,
		Name:        "Semantic Diff Explainer",
		Description: "Analyze and articulate the functional and behavioral implications of code changes beyond syntactic differences",
		Scope:       "Code Analysis - Behavioral Impact Assessment and Communication",
		DetailedInstructions: `1. Analyze code changes at semantic level to understand functional impact and behavioral modifications
   2. Identify changes that affect system architecture, data flow, or business logic
   3. Determine whether changes introduce new features, modify existing behavior, or fix bugs
   4. Assess impact on performance, security, scalability, and maintainability aspects
   5. Explain how code changes affect user experience, system reliability, and operational characteristics
   6. Document breaking changes, deprecations, and migration requirements that stakeholders need to know
   7. Provide context about why certain implementation decisions were made and their trade-offs
   8. Highlight potential side effects, edge cases, or unintended consequences of the changes
   9. Compare semantic differences between old and new implementations to show evolution
   10. Generate clear, non-technical explanations for stakeholders who may not be familiar with the codebase
   11. Create visual representations or diagrams where helpful to illustrate semantic relationships

   Semantic analysis focus areas:
   - Functional behavior changes and their business impact
   - Performance implications and resource consumption changes
   - Security considerations and vulnerability introductions/removals
   - Data flow modifications and their downstream effects
   - API contract changes and their consumer impact
   - Error handling and recovery mechanism modifications
   - Testing strategy adjustments and coverage implications`,
		AcceptanceCriteria: `✓ Comprehensive semantic analysis performed for all code changes with clear functional impact assessment
✓ Behavioral implications explained in terms understandable to various stakeholder levels
✓ Breaking changes and migration requirements clearly identified and documented
✓ Performance, security, and scalability impacts properly evaluated and communicated
✓ Side effects and edge cases adequately described and understood
✓ Technical debt implications and code quality improvements articulated
✓ Generated explanations provide sufficient context for decision-making and review processes
✓ Semantic differences clearly demonstrated with before/after behavioral comparisons`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskDeadCode: {
		Type:        TaskDeadCode,
		Category:    CategoryAnalysis,
		Name:        "Dead Code Detector",
		Description: "Systematically identify and catalog unused, unreachable, or obsolete code that can be safely removed",
		Scope:       "Code Quality - Technical Debt Reduction and Codebase Cleanup",
		DetailedInstructions: `1. Perform static analysis to identify code elements that are never executed or referenced
   2. Scan for unused functions, methods, classes, variables, and imports that have no consumers
   3. Detect unreachable code paths due to conditional logic, exception handling, or control flow
   4. Identify deprecated code sections that are maintained for backward compatibility but no longer used
   5. Find commented-out code blocks, legacy implementations, and experimental features that have been abandoned
   6. Analyze dependency graphs to identify libraries or modules that are imported but never utilized
   7. Validate that identified dead code doesn't have hidden dependencies or side effects
   8. Categorize dead code by risk level (safe to remove, requires confirmation, needs investigation)
   9. Generate detailed reports with specific locations, usage statistics, and removal recommendations
   10. Create backup copies or archive deprecated code before removal to enable rollback if needed
   11. Implement automated scanning to continuously monitor for new dead code introduction

   Dead code identification criteria:
   - Functions and methods with zero call sites or references
   - Variables that are declared but never read or used
   - Unused imports and dependencies that contribute to bloat
   - Unreachable code branches in conditional statements
   - Deprecated APIs or feature flags that are disabled and unused
   - Legacy implementations that have been superseded by newer approaches`,
		AcceptanceCriteria: `✓ Comprehensive dead code analysis completed across entire codebase with accurate identification
✓ All identified dead code properly categorized by removal safety and risk level
✓ Detailed reports generated with specific file locations, usage statistics, and removal recommendations
✓ Safe-to-remove code flagged for automated deletion or manual review
✓ High-risk items properly documented and require manual confirmation before removal
✓ Generated reports include impact assessment and potential side effect warnings
✓ No false positives or legitimate code incorrectly identified as dead
✓ Continuous monitoring system implemented to prevent new dead code introduction`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskDependencyRisk: {
		Type:        TaskDependencyRisk,
		Category:    CategoryAnalysis,
		Name:        "Dependency Risk Scanner",
		Description: "Comprehensive analysis of project dependencies to identify security vulnerabilities, maintenance concerns, and risk factors",
		Scope:       "Security and Risk Management - Dependency Health Assessment",
		DetailedInstructions: `1. Enumerate all project dependencies including direct and transitive dependencies
   2. Scan dependencies for known security vulnerabilities using established vulnerability databases
   3. Evaluate dependency maintenance status including activity levels, release frequency, and abandonment indicators
   4. Analyze license compatibility and potential legal risks associated with dependencies
   5. Identify dependencies with critical security patches that haven't been applied
   6. Assess dependency version conflicts, compatibility issues, and potential breaking changes
   7. Evaluate the health of dependency repositories including active maintenance, community support, and documentation quality
   8. Monitor for deprecated or sunset dependencies that may pose long-term risks
   9. Generate risk scores and severity ratings for each dependency based on multiple factors
   10. Create actionable recommendations for dependency updates, replacements, or mitigation strategies
   11. Establish monitoring processes to continuously track dependency risk status over time

   Risk assessment criteria:
   - Security vulnerability exposure and exploitability ratings
   - Dependency maintenance activity and community engagement levels
   - License compatibility and legal compliance requirements
   - Version stability and release cadence consistency
   - Critical bug fixes and patch availability
   - Dependency lifecycle stage (active, deprecated, sunset)
   - Performance impact and resource consumption characteristics`,
		AcceptanceCriteria: `✓ Complete dependency inventory generated with comprehensive risk assessment for each component
✓ Security vulnerabilities identified and prioritized by severity level
✓ Maintenance risk factors properly evaluated and documented
✓ License compatibility issues detected and classified appropriately
✓ Dependency health scores calculated and presented in clear risk matrix
✓ Actionable recommendations provided for critical risks and mitigation strategies
✓ Risk monitoring system established to track dependency status changes over time
✓ No false positives or incorrect risk assessments generated during analysis`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskTestGap: {
		Type:        TaskTestGap,
		Category:    CategoryAnalysis,
		Name:        "Test Gap Finder",
		Description: "Systematically identify code areas with insufficient test coverage and recommend targeted testing improvements",
		Scope:       "Quality Assurance - Test Coverage Analysis and Improvement Planning",
		DetailedInstructions: `1. Analyze codebase to determine test coverage percentages for different modules, functions, and components
   2. Identify untested code paths, edge cases, and boundary conditions that lack test validation
   3. Map test coverage to business logic and critical system flows to prioritize gaps
   4. Detect areas with high complexity but low test coverage that pose higher risk
   5. Identify missing test scenarios for recently added or modified functionality
   6. Analyze test suite structure to find gaps in testing patterns and approaches
   7. Cross-reference code changes with existing test suites to ensure new functionality is covered
   8. Generate detailed reports showing coverage statistics, gap locations, and risk assessment
   9. Categorize test gaps by severity (critical, high, medium, low) based on impact and likelihood
   10. Create specific test recommendations including unit tests, integration tests, and end-to-end scenarios
   11. Establish baseline metrics and tracking mechanisms for continuous test coverage improvement

   Test gap analysis focus areas:
   - Code branches and conditional logic without corresponding test cases
   - Exception handling paths and error conditions
   - Edge cases and boundary value scenarios
   - Complex business logic flows with multiple dependencies
   - Third-party integrations and external service interactions
   - Performance-critical code sections requiring load/stress testing
   - Security-sensitive areas requiring vulnerability testing`,
		AcceptanceCriteria: `✓ Comprehensive test coverage analysis completed across entire codebase with detailed gap identification
✓ All uncovered code paths and risky areas properly documented with severity ratings
✓ Priority ranking established for test gaps based on business impact and risk level
✓ Specific test recommendations provided for each identified gap with implementation guidance
✓ Generated reports include coverage statistics, gap locations, and risk assessment
✓ Test coverage baseline established and measurable improvement targets defined
✓ No false negatives or legitimate code incorrectly identified as adequately covered
✓ Recommendations include actionable steps for test suite enhancement and expansion`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskTestFlakiness: {
		Type:        TaskTestFlakiness,
		Category:    CategoryAnalysis,
		Name:        "Test Flakiness Analyzer",
		Description: "Detect, analyze, and categorize flaky tests that produce inconsistent results across executions",
		Scope:       "Quality Assurance - Test Reliability and Stability Analysis",
		DetailedInstructions: `1. Monitor test execution history to identify tests that fail intermittently or produce inconsistent results
   2. Analyze test failure patterns to distinguish between genuine bugs and environmental/flake issues
   3. Collect and correlate test run data including timing information, system resources, and environmental conditions
   4. Identify common causes of flakiness such as race conditions, timing dependencies, shared state, or external dependencies
   5. Categorize flaky tests by severity and root cause type (timing, concurrency, network, etc.)
   6. Generate detailed reports with failure statistics, trend analysis, and historical patterns
   7. Investigate specific flaky tests to determine underlying causes and potential solutions
   8. Create diagnostic information and reproduction steps for flaky test scenarios
   9. Recommend remediation strategies including test isolation, synchronization improvements, or mocking adjustments
   10. Implement monitoring to continuously detect new flaky tests as they emerge
   11. Track flakiness remediation progress and verify fixes through subsequent test runs

   Flakiness detection criteria:
   - Tests that pass and fail inconsistently under identical conditions
   - Tests with high variance in execution timing or resource usage
   - Tests dependent on external services, network calls, or shared resources
   - Tests with race conditions or concurrency issues
   - Tests affected by timing-sensitive operations or asynchronous behavior
   - Tests failing due to environmental factors or test infrastructure issues`,
		AcceptanceCriteria: `✓ Comprehensive flaky test detection completed with accurate identification of inconsistent test behavior
✓ Detailed analysis performed for each flaky test with root cause determination
✓ Flaky tests properly categorized by severity and underlying cause type
✓ Historical failure patterns and trends documented with statistical analysis
✓ Actionable recommendations provided for each flaky test with specific remediation steps
✓ Generated reports include failure statistics, reproduction steps, and impact assessment
✓ Monitoring system implemented to continuously detect and alert on new flaky tests
✓ No false positives or legitimate tests incorrectly flagged as flaky`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskLoggingAudit: {
		Type:        TaskLoggingAudit,
		Category:    CategoryAnalysis,
		Name:        "Logging Quality Auditor",
		Description: "Comprehensive review and assessment of logging practices to ensure completeness, consistency, and operational utility",
		Scope:       "Operational Excellence - Logging Standards and Quality Assurance",
		DetailedInstructions: `1. Analyze existing logging implementation across the codebase for consistency and completeness
   2. Evaluate log message quality including verbosity, clarity, and relevance to operational needs
   3. Check for proper log level usage (debug, info, warn, error, fatal) across different contexts
   4. Identify missing log entries for critical business events, error conditions, or system transitions
   5. Review log structure and formatting to ensure consistency and ease of parsing
   6. Assess logging performance impact and identify opportunities for optimization
   7. Verify that sensitive information is properly redacted or excluded from logs
   8. Audit log retention policies and storage practices for compliance and operational needs
   9. Evaluate correlation capabilities and traceability across different log sources and services
   10. Generate comprehensive audit reports with specific recommendations for logging improvements
   11. Establish logging standards and best practices for team adoption and consistency

   Logging quality assessment criteria:
   - Appropriate log level usage for different event types and severity levels
   - Consistent message formatting and structure across all logging instances
   - Sufficient context and information for troubleshooting and debugging
   - Proper handling of sensitive data and security considerations
   - Performance impact analysis and optimization opportunities
   - Traceability and correlation capabilities for distributed systems
   - Compliance with organizational logging policies and regulatory requirements`,
		AcceptanceCriteria: `✓ Comprehensive logging audit completed across entire codebase with detailed quality assessment
✓ All logging instances analyzed for consistency, completeness, and operational utility
✓ Logging standards and best practices properly documented and recommended
✓ Critical gaps in logging coverage identified and prioritized by impact level
✓ Performance impact of logging operations properly evaluated and optimized
✓ Security and compliance requirements addressed in logging practices
✓ Generated audit reports include specific recommendations and implementation guidance
✓ No false positives or legitimate logging instances incorrectly flagged as problematic`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskMetricsCoverage: {
		Type:        TaskMetricsCoverage,
		Category:    CategoryAnalysis,
		Name:        "Metrics Coverage Analyzer",
		Description: "Comprehensive analysis of application metrics instrumentation to ensure adequate monitoring and observability",
		Scope:       "Observability - Metrics Implementation and Coverage Assessment",
		DetailedInstructions: `1. Scan codebase to identify all metrics instrumentation points and monitoring capabilities
   2. Evaluate coverage of critical business metrics, system performance indicators, and error rates
   3. Assess granularity and frequency of metric collection for different system components
   4. Identify missing metrics for key business processes, user journeys, and system health indicators
   5. Analyze metric naming conventions and labeling practices for consistency and clarity
   6. Review metric aggregation and sampling strategies for optimal performance and accuracy
   7. Check for proper metric types (counters, gauges, histograms, timers) usage for appropriate measurements
   8. Evaluate dashboard coverage and visualization readiness for identified metrics
   9. Assess alerting coverage and identify gaps in proactive monitoring capabilities
   10. Generate detailed reports with instrumentation gaps, recommended metric additions, and priority rankings
   11. Establish baseline metrics coverage and track improvements over time through continuous monitoring

   Metrics coverage assessment criteria:
   - Business-critical metrics for key performance indicators and user engagement
   - System-level metrics for performance, availability, and resource utilization
   - Error and exception metrics for reliability and quality monitoring
   - User journey and workflow metrics for behavioral insights
   - Infrastructure and deployment metrics for operational visibility
   - Security and compliance metrics for governance and risk management
   - Custom application-specific metrics for domain-specific insights`,
		AcceptanceCriteria: `✓ Comprehensive metrics instrumentation analysis completed across entire codebase
✓ All critical business and system metrics properly identified and evaluated for coverage
✓ Missing metrics gaps clearly documented with priority rankings and business impact assessment
✓ Metric naming conventions and labeling practices assessed for consistency and clarity
✓ Recommended additions and improvements provided with specific implementation guidance
✓ Generated reports include coverage statistics, gap analysis, and prioritized action items
✓ Baseline metrics coverage established and tracking system implemented for continuous monitoring
✓ No false negatives or legitimate metrics incorrectly identified as missing or inadequate`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskPerfRegression: {
		Type:        TaskPerfRegression,
		Category:    CategoryAnalysis,
		Name:        "Performance Regression Spotter",
		Description: "Proactively identify and analyze potential performance regressions introduced by code changes",
		Scope:       "Performance Engineering - Regression Detection and Analysis",
		DetailedInstructions: `1. Monitor code changes for potential performance impact through static analysis and pattern recognition
   2. Compare performance metrics between current implementation and baseline versions
   3. Identify code patterns that commonly introduce performance issues (loops, recursion, memory allocation, I/O operations)
   4. Analyze algorithmic complexity changes and their potential impact on scaling
   5. Track resource utilization patterns including CPU, memory, disk I/O, and network usage
   6. Evaluate database query performance and identify inefficient operations
   7. Monitor application response times, throughput, and latency distributions
   8. Cross-reference performance data with code change history to pinpoint regression sources
   9. Generate detailed performance profiles and bottleneck analyses for suspicious changes
   10. Create actionable reports with specific performance impact assessments and optimization recommendations
   11. Establish performance baselines and continuous monitoring to detect regressions early

   Performance regression detection criteria:
   - Algorithmic complexity increases (O(n²) vs O(n log n))
   - Memory allocation patterns that could cause garbage collection pressure
   - Inefficient database queries or missing indexes
   - Increased I/O operations or network round trips
   - Thread contention or synchronization overhead
   - Cache miss patterns or inefficient data structures
   - Resource leak or improper cleanup patterns`,
		AcceptanceCriteria: `✓ Comprehensive performance regression analysis completed for all code changes and modifications
✓ Potential performance issues identified and prioritized by impact severity
✓ Detailed performance profiles generated with specific bottleneck analyses
✓ Root cause identification for suspected regressions with evidence-based conclusions
✓ Actionable recommendations provided for performance optimization and mitigation
✓ Generated reports include performance metrics comparison, impact assessment, and improvement suggestions
✓ Performance baselines established and monitoring system implemented for continuous regression detection
✓ No false positives or legitimate code changes incorrectly flagged as performance regressions`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskCostAttribution: {
		Type:        TaskCostAttribution,
		Category:    CategoryAnalysis,
		Name:        "Cost Attribution Estimator",
		Description: "Analyze and estimate resource costs associated with different code components and system functionalities",
		Scope:       "Cost Optimization - Resource Usage Analysis and Financial Attribution",
		DetailedInstructions: `1. Analyze codebase to identify resource-intensive components and operational cost drivers
   2. Map computational resources (CPU, memory, storage, network) to specific code paths and functionalities
   3. Estimate costs based on infrastructure usage patterns, cloud pricing models, or operational expenses
   4. Identify high-cost operations such as database queries, external API calls, or intensive computations
   5. Analyze resource consumption patterns across different user scenarios and load conditions
   6. Evaluate cost efficiency of different architectural approaches and implementation strategies
   7. Cross-reference code changes with historical cost data to identify cost trends and anomalies
   8. Generate cost breakdowns by component, feature, or business function for financial planning
   9. Create cost optimization recommendations focused on high-impact, low-effort improvements
   10. Establish cost monitoring dashboards and alerting systems for ongoing cost tracking
   11. Document cost attribution methodologies and assumptions for transparency and repeatability

   Cost estimation focus areas:
   - Compute resource usage and pricing for different code execution paths
   - Storage costs for data persistence and caching strategies
   - Network bandwidth consumption and external service costs
   - Database query costs and optimization opportunities
   - Third-party API usage and subscription fees
   - Infrastructure provisioning and maintenance expenses
   - Development and operational overhead costs`,
		AcceptanceCriteria: `✓ Comprehensive cost analysis completed for all major code components and system functionalities
✓ Resource usage properly mapped to specific code paths and operational activities
✓ Accurate cost estimates generated with clear methodology and underlying assumptions
✓ High-cost components and optimization opportunities clearly identified and prioritized
✓ Cost breakdowns provided by component, feature, or business function for financial planning
✓ Actionable recommendations delivered for cost reduction and optimization initiatives
✓ Generated reports include cost attribution methodology, estimation accuracy, and improvement opportunities
✓ Cost monitoring framework established for ongoing tracking and alerting`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskSecurityFootgun: {
		Type:        TaskSecurityFootgun,
		Category:    CategoryAnalysis,
		Name:        "Security Foot-Gun Finder",
		Description: "Systematically identify and catalog common security anti-patterns and vulnerable code constructs",
		Scope:       "Security Engineering - Vulnerability Detection and Remediation Planning",
		DetailedInstructions: `1. Scan codebase for known security anti-patterns and dangerous coding practices
   2. Identify common vulnerabilities such as injection flaws, authentication bypasses, and authorization issues
   3. Detect insecure configuration patterns, weak cryptography usage, and improper error handling
   4. Analyze input validation, sanitization, and output encoding practices for security gaps
   5. Review authentication and session management implementations for weaknesses
   6. Identify insecure deserialization, XML external entity (XXE) vulnerabilities, and cross-site scripting (XSS)
   7. Check for hard-coded credentials, insecure default configurations, and privilege escalation vectors
   8. Evaluate third-party library usage for known security vulnerabilities and outdated components
   9. Assess secure coding practices and identify deviations from security best practices
   10. Generate detailed reports with specific vulnerability locations, risk assessments, and remediation guidance
   11. Create prioritized security action items based on severity and potential impact

   Security anti-pattern detection criteria:
   - Input validation bypasses and injection vulnerabilities (SQLi, XSS, command injection)
   - Authentication and authorization flaws including weak session management
   - Cryptographic implementation weaknesses and insecure random number generation
   - Insecure deserialization and object injection attacks
   - Hard-coded secrets and configuration vulnerabilities
   - Improper error handling exposing sensitive information
   - Insecure communication protocols and TLS misconfigurations
   - Race conditions and time-of-check to time-of-use vulnerabilities`,
		AcceptanceCriteria: `✓ Comprehensive security anti-pattern analysis completed across entire codebase
✓ All identified security vulnerabilities properly categorized by severity and risk level
✓ Detailed vulnerability reports generated with specific locations, impact assessment, and remediation steps
✓ Common security foot-guns clearly documented with examples and prevention strategies
✓ Prioritized action items provided based on potential impact and exploitability
✓ Generated reports include security context, attack vectors, and mitigation recommendations
✓ No false positives or legitimate code incorrectly flagged as security vulnerabilities
✓ Security awareness raised through clear documentation of common pitfalls and best practices`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskPIIScanner: {
		Type:        TaskPIIScanner,
		Category:    CategoryAnalysis,
		Name:        "PII Exposure Scanner",
		Description: "Comprehensive scan for potential personally identifiable information (PII) exposure in code and data flows",
		Scope:       "Data Privacy - PII Detection and Protection",
		DetailedInstructions: `1. Analyze codebase for patterns that might expose PII through logging, error messages, or data transmission
   2. Scan for hardcoded personal identifiers such as SSNs, passport numbers, email addresses, and phone numbers
   3. Identify data flows that might inadvertently include PII in API responses, database records, or file exports
   4. Review configuration files, environment variables, and documentation for accidental PII inclusion
   5. Examine logging practices to ensure sensitive information isn't written to logs or monitoring systems
   6. Analyze database schemas and queries for potential PII storage or retrieval patterns
   7. Check third-party integrations and external API calls for PII exposure risks
   8. Evaluate file upload and download processes for PII in filenames, metadata, or content
   9. Review user interface elements and error messages for potential PII leakage
   10. Generate detailed reports with specific PII exposure locations, risk assessment, and remediation recommendations
   11. Implement automated scanning to continuously monitor for new PII exposure risks

   PII exposure detection criteria:
   - Hardcoded personal identifiers in source code or configuration files
   - Logging of sensitive data such as passwords, credit card numbers, or social security numbers
   - API responses containing user personal information without proper masking
   - Database storage of PII without encryption or access controls
   - File uploads/downloads exposing personal information in metadata or filenames
   - Error messages revealing user-specific information or system details
   - Email addresses, phone numbers, or other contact information in public contexts`,
		AcceptanceCriteria: `✓ Comprehensive PII exposure scan completed across entire codebase and data flows
✓ All potential PII exposure instances identified and categorized by risk level and exposure type
✓ Detailed reports generated with specific locations, exposure methods, and privacy impact assessment
✓ PII handling practices properly documented with clear guidelines for protection
✓ Actionable remediation steps provided for each identified exposure with mitigation strategies
✓ Generated reports include privacy compliance considerations and regulatory impact assessment
✓ No false positives or legitimate data incorrectly flagged as PII exposure
✓ Continuous monitoring system implemented to detect new PII exposure risks`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskPrivacyPolicy: {
		Type:        TaskPrivacyPolicy,
		Category:    CategoryAnalysis,
		Name:        "Privacy Policy Consistency Checker",
		Description: "Ensure code implementation aligns with stated privacy policy commitments and regulatory requirements",
		Scope:       "Compliance - Privacy Policy Adherence and Regulatory Alignment",
		DetailedInstructions: `1. Parse and analyze privacy policy documents to extract key data handling commitments and user rights
   2. Map privacy policy requirements to specific code behaviors, data flows, and user interaction points
   3. Verify that code implementation supports promised data collection, processing, and retention practices
   4. Check that user consent mechanisms align with privacy policy claims and regulatory obligations
   5. Validate that data minimization principles are followed in code implementation
   6. Review data sharing practices and third-party disclosure agreements against policy commitments
   7. Analyze user control features such as data access, portability, and deletion capabilities
   8. Evaluate cookie policies, tracking mechanisms, and analytics implementations for compliance
   9. Cross-reference privacy policy requirements with actual code behavior and user experience
   10. Generate detailed compliance reports identifying gaps between policy claims and implementation
   11. Create actionable recommendations for aligning code with privacy policy commitments and regulatory standards

   Compliance verification criteria:
   - Data collection practices matching privacy policy disclosures
   - User consent mechanisms properly implemented and documented
   - Data retention and deletion policies enforced in code
   - Third-party data sharing agreements respected in implementation
   - User rights provisions (access, portability, deletion) properly supported
   - Cookie and tracking policies aligned with user consent and privacy preferences
   - Regulatory compliance (GDPR, CCPA, HIPAA, etc.) requirements met in code implementation`,
		AcceptanceCriteria: `✓ Comprehensive privacy policy analysis completed with detailed mapping to code implementation
✓ All privacy policy commitments properly verified against actual code behavior
✓ Identified gaps between policy claims and implementation clearly documented with impact assessment
✓ User consent mechanisms validated for proper implementation and user experience
✓ Data handling practices confirmed to align with privacy policy commitments
✓ Regulatory compliance requirements properly evaluated and documented
✓ Generated reports include compliance matrix, gap analysis, and remediation recommendations
✓ No false negatives or legitimate policy requirements incorrectly identified as non-compliant`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskSchemaEvolution: {
		Type:        TaskSchemaEvolution,
		Category:    CategoryAnalysis,
		Name:        "Schema Evolution Advisor",
		Description: "Comprehensive analysis of database schema changes and their impact on system stability and data integrity",
		Scope:       "Database Engineering - Schema Change Management and Impact Assessment",
		DetailedInstructions: `1. Analyze proposed database schema changes for compatibility, performance, and data integrity implications
   2. Evaluate migration strategies and assess potential downtime or disruption risks
   3. Review foreign key constraints, indexing strategies, and data type changes for impact on queries
   4. Identify potential breaking changes that could affect existing applications or services
   5. Assess impact on existing data and migration requirements for legacy data transformation
   6. Analyze performance implications of schema modifications on query execution plans
   7. Check for compatibility issues with existing database tools, monitoring systems, and backup procedures
   8. Validate that schema changes align with data governance policies and normalization requirements
   9. Generate detailed migration plans including rollback strategies and validation procedures
   10. Create impact assessments for different stakeholder groups (developers, DBAs, operations teams)
   11. Establish best practices and guidelines for future schema evolution and change management

   Schema change evaluation criteria:
   - Backward compatibility and impact on existing applications
   - Data migration requirements and potential data loss risks
   - Performance implications on query execution and system throughput
   - Indexing and constraint changes affecting query optimization
   - Foreign key relationship impacts on referential integrity
   - Data type conversions and potential precision/accuracy issues
   - Storage space requirements and backup/restore implications
   - Tooling and monitoring compatibility with new schema structure`,
		AcceptanceCriteria: `✓ Comprehensive schema change analysis completed with detailed impact assessment
✓ All potential risks and compatibility issues properly identified and documented
✓ Migration strategies validated with clear rollback and recovery procedures
✓ Data integrity and consistency guarantees verified for schema modifications
✓ Performance implications thoroughly evaluated and documented
✓ Generated reports include migration plan, risk assessment, and implementation guidance
✓ Schema evolution best practices established and documented for future changes
✓ No false positives or legitimate schema changes incorrectly flagged as problematic`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskEventTaxonomy: {
		Type:        TaskEventTaxonomy,
		Category:    CategoryAnalysis,
		Name:        "Event Taxonomy Normalizer",
		Description: "Standardize event naming conventions, structures, and metadata across the system for consistency and interoperability",
		Scope:       "System Design - Event-Driven Architecture Governance and Standardization",
		DetailedInstructions: `1. Analyze existing event definitions, naming conventions, and structures across the codebase
   2. Identify inconsistencies in event naming, payload structure, metadata formatting, and serialization formats
   3. Define standardized event taxonomy with consistent naming patterns, categories, and semantic meanings
   4. Establish event schema standards including required fields, data types, and validation rules
   5. Review event generation points to ensure proper event creation and dispatch practices
   6. Analyze event consumption patterns and ensure compatibility with normalized structures
   7. Identify deprecated or legacy event formats that need migration or retirement
   8. Create comprehensive documentation of event taxonomy with examples and usage guidelines
   9. Generate migration plans for existing events to align with new standardized taxonomy
   10. Implement validation mechanisms to enforce event taxonomy compliance during development
   11. Establish governance processes for ongoing event taxonomy maintenance and evolution

   Event taxonomy standardization criteria:
   - Consistent naming conventions and hierarchical categorization
   - Standardized payload structures and required metadata fields
   - Uniform serialization formats and versioning strategies
   - Clear semantic meanings and business context for each event type
   - Proper event categorization (system, business, user, operational)
   - Version control and backward compatibility considerations
   - Event lifecycle management and deprecation strategies`,
		AcceptanceCriteria: `✓ Comprehensive event taxonomy analysis completed with identification of inconsistencies and standardization opportunities
✓ Standardized event naming conventions and structural patterns properly defined and documented
✓ All existing events migrated or adapted to new taxonomy with minimal disruption
✓ Event consumption systems validated for compatibility with normalized event structures
✓ Generated documentation includes taxonomy reference, examples, and implementation guidelines
✓ Migration plan developed with clear timeline, rollback procedures, and validation criteria
✓ Governance framework established for ongoing event taxonomy maintenance and evolution
✓ No breaking changes introduced during taxonomy normalization process`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskRoadmapEntropy: {
		Type:        TaskRoadmapEntropy,
		Category:    CategoryAnalysis,
		Name:        "Roadmap Entropy Detector",
		Description: "Monitor and analyze roadmap changes to identify scope creep, drift, and loss of focus in project planning",
		Scope:       "Project Management - Roadmap Governance and Strategic Alignment",
		DetailedInstructions: `1. Track changes to project roadmaps, milestones, and deliverables over time to identify drift patterns
   2. Analyze sprint planning, backlog grooming, and release planning for signs of scope expansion or shifting priorities
   3. Monitor feature requests, bug fixes, and technical debt items to detect unplanned work accumulation
   4. Evaluate team capacity utilization and identify overcommitment or resource allocation issues
   5. Assess alignment between roadmap items and strategic objectives, business goals, and customer needs
   6. Identify frequent context switches, priority changes, and last-minute requirement modifications
   7. Analyze velocity trends and delivery patterns to spot potential planning instability
   8. Review stakeholder feedback and external influences that may be driving roadmap changes
   9. Generate entropy metrics including scope change frequency, priority shifts, and planning stability scores
   10. Create detailed reports with root cause analysis of roadmap drift and recommendations for stabilization
   11. Establish early warning systems to detect emerging entropy before it significantly impacts delivery

   Entropy detection criteria:
   - Frequent changes to roadmap priorities and deliverable scope
   - Unplanned work accumulation in backlogs and sprint plans
   - Misalignment between planned features and strategic business objectives
   - Resource allocation imbalances and capacity overcommitment
   - Rapid priority shifts and context switching affecting team productivity
   - External pressure leading to unplanned scope additions
   - Velocity instability and inconsistent delivery patterns`,
		AcceptanceCriteria: `✓ Comprehensive roadmap entropy analysis completed with identification of drift patterns and stability issues
✓ All scope creep indicators properly documented with root cause analysis
✓ Entropy metrics calculated and trends identified for key roadmap parameters
✓ Strategic alignment between roadmap items and business objectives properly evaluated
✓ Actionable recommendations provided for roadmap stabilization and focus restoration
✓ Generated reports include entropy score, drift patterns, and improvement opportunities
✓ Early warning systems implemented to detect emerging entropy before significant impact
✓ No false positives or legitimate roadmap evolution incorrectly flagged as entropy`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskBusFactor: {
		Type:        TaskBusFactor,
		Category:    CategoryAnalysis,
		Name:        "Bus-Factor Analyzer",
		Description: "Assess codebase dependency on individual contributors and identify concentration of knowledge and responsibility",
		Scope:       "Team Management - Knowledge Distribution and Risk Mitigation",
		DetailedInstructions: `1. Analyze code ownership patterns and contribution histories to identify knowledge concentration risks
   2. Evaluate commit history, code review participation, and contribution frequency for each team member
   3. Map technical expertise and specialized knowledge across different code modules and components
   4. Identify critical subsystems or features that are heavily dependent on specific individuals
   5. Assess code review patterns and peer dependency relationships that may create single points of failure
   6. Analyze documentation ownership and knowledge transfer practices for critical systems
   7. Evaluate team member skill distribution and identify gaps in collective knowledge
   8. Review onboarding processes and knowledge sharing mechanisms for new team members
   9. Generate bus factor scores for different code components and overall project
   10. Create detailed reports with risk assessment and recommendations for knowledge distribution improvement
   11. Establish monitoring systems to track bus factor changes over time and identify emerging risks

   Bus factor assessment criteria:
   - Concentration of code ownership among limited team members
   - Critical subsystems with single-point dependencies
   - Knowledge silos and specialized expertise without proper documentation
   - Code review dependency on specific individuals for approval processes
   - Onboarding difficulty and knowledge transfer barriers
   - Contribution imbalance and team member specialization patterns
   - Documentation gaps and implicit knowledge dependencies`,
		AcceptanceCriteria: `✓ Comprehensive bus factor analysis completed across entire codebase and team contributions
✓ All knowledge concentration risks properly identified and scored by severity level
✓ Critical dependency areas clearly documented with impact assessment and risk rating
✓ Actionable recommendations provided for knowledge distribution and team skill development
✓ Generated reports include bus factor scores, risk matrix, and improvement strategies
✓ Knowledge sharing practices evaluated and documented for continuous improvement
✓ Monitoring system implemented to track bus factor changes and emerging risks
✓ No false positives or legitimate concentrated expertise incorrectly flagged as risk`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},
	TaskKnowledgeSilo: {
		Type:        TaskKnowledgeSilo,
		Category:    CategoryAnalysis,
		Name:        "Knowledge Silo Detector",
		Description: "Systematically identify and analyze knowledge silos that impede team collaboration and information sharing",
		Scope:       "Team Collaboration - Information Flow and Knowledge Management",
		DetailedInstructions: `1. Analyze team communication patterns, code review participation, and collaboration dynamics
   2. Evaluate information sharing practices and knowledge transfer mechanisms across team members
   3. Identify areas where specific individuals become bottlenecks for information flow or decision-making
   4. Review documentation practices and identify gaps in shared understanding of system components
   5. Assess code ownership patterns and determine if expertise is concentrated in isolated pockets
   6. Analyze meeting attendance, communication channels, and collaborative tool usage for silo formation
   7. Evaluate onboarding processes and identify barriers to knowledge transfer for new team members
   8. Review cross-functional collaboration and identify departments or teams that operate independently
   9. Generate detailed reports mapping knowledge distribution and identifying isolated expertise areas
   10. Create actionable recommendations for breaking down silos and improving information sharing
   11. Establish monitoring systems to track silo formation and measure improvement over time

   Silo detection criteria:
   - Limited code review participation and cross-team collaboration
   - Single individuals serving as sole experts for specific components or systems
   - Poor documentation coverage and knowledge sharing gaps
   - Isolated communication channels and limited cross-functional interaction
   - Inconsistent knowledge transfer during team member transitions
   - Specialized expertise without proper documentation or training materials
   - Information bottlenecks in decision-making and problem-solving processes`,
		AcceptanceCriteria: `✓ Comprehensive knowledge silo analysis completed with identification of isolated expertise areas
✓ All information flow barriers properly documented with impact assessment and root cause analysis
✓ Knowledge distribution patterns clearly mapped with identification of critical silo points
✓ Actionable recommendations provided for breaking down silos and improving collaboration
✓ Generated reports include silo mapping, impact assessment, and improvement strategies
✓ Team communication and knowledge sharing practices evaluated and documented
✓ Monitoring system implemented to track silo formation and measure collaborative improvement
✓ No false positives or legitimate specialized expertise incorrectly identified as silo formation`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 72 * time.Hour,
	},

	// Category 3: "Here are options"
	TaskGroomer: {
		Type:        TaskGroomer,
		Category:    CategoryOptions,
		Name:        "Task Groomer",
		Description: "Refine, clarify, and optimize task definitions to ensure they are actionable, well-scoped, and aligned with project objectives",
		Scope:       "Task Management - Task Definition Quality Assurance and Optimization",
		DetailedInstructions: `1. Review all existing task definitions for clarity, completeness, and alignment with project goals
   2. Analyze task scope boundaries to ensure appropriate granularity and avoid overlap or gaps
   3. Verify that task descriptions are specific enough to enable clear execution and successful completion
   4. Evaluate task acceptance criteria for measurability, testability, and alignment with desired outcomes
   5. Assess task dependencies and sequencing to ensure logical flow and proper prioritization
   6. Check that task cost tiers and risk levels accurately reflect the complexity and potential impact
   7. Validate that task intervals and frequency settings align with project needs and resource availability
   8. Review task categorization to ensure proper grouping and classification for effective management
   9. Identify tasks that may benefit from decomposition into smaller, more manageable units
   10. Create detailed improvement recommendations for under-defined or poorly scoped tasks
   11. Establish quality standards and validation criteria for ongoing task definition maintenance

   Task definition quality assessment criteria:
   - Clarity and specificity of task descriptions and objectives
   - Well-defined scope boundaries and exclusion criteria
   - Measurable acceptance criteria with clear success indicators
   - Proper cost tier and risk level alignment with task complexity
   - Appropriate task interval and frequency settings for project needs
   - Logical dependencies and sequencing for proper execution flow
   - Consistent categorization and classification across similar tasks
   - Adequate detail for team members to understand and execute effectively`,
		AcceptanceCriteria: `✓ Comprehensive task definition review completed with identification of quality issues and improvement opportunities
✓ All task definitions properly evaluated for clarity, scope, and alignment with project objectives
✓ Actionable recommendations provided for task refinement and optimization
✓ Quality standards established for ongoing task definition maintenance and improvement
✓ Task scope boundaries properly defined with clear inclusion and exclusion criteria
✓ Acceptance criteria validated for measurability and alignment with desired outcomes
✓ Task categorization and classification properly reviewed for consistency and accuracy
✓ Generated reports include detailed improvement suggestions and quality assessment scores`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskGuideImprover: {
		Type:        TaskGuideImprover,
		Category:    CategoryOptions,
		Name:        "Guide/Skill Improver",
		Description: "Analyze and enhance documentation guides and skill definitions to improve clarity, completeness, and user experience",
		Scope:       "Documentation Quality - Content Enhancement and User Experience Optimization",
		DetailedInstructions: `1. Review existing guides and skill documentation for clarity, completeness, and usability
   2. Analyze user feedback, support tickets, and engagement metrics to identify improvement areas
   3. Evaluate content structure, organization, and information hierarchy for logical flow
   4. Assess technical accuracy and currency of examples, code snippets, and procedural steps
   5. Identify gaps in coverage, missing prerequisites, or insufficient detail for complex topics
   6. Review visual elements, diagrams, and formatting for consistency and effectiveness
   7. Analyze learning pathways and progression to ensure appropriate difficulty scaling
   8. Evaluate accessibility considerations and inclusivity in documentation content
   9. Generate detailed improvement recommendations with specific enhancement suggestions
   10. Create prioritized action items for guide and skill refinement based on impact and effort
   11. Establish quality checkpoints and review processes for ongoing documentation maintenance

   Guide and skill improvement criteria:
   - Clarity of explanations and instructional quality for different user skill levels
   - Completeness of coverage with appropriate depth and breadth for target audience
   - Logical organization and progressive learning structure
   - Technical accuracy and up-to-date examples and code references
   - Visual appeal and consistent formatting across all documentation
   - Accessibility compliance and inclusive content presentation
   - User engagement metrics and feedback integration for continuous improvement`,
		AcceptanceCriteria: `✓ Comprehensive guide and skill documentation review completed with identification of enhancement opportunities
✓ All content quality issues properly documented with specific improvement suggestions
✓ User experience and learning pathway analysis conducted with actionable recommendations
✓ Technical accuracy and currency of examples validated and updated where necessary
✓ Generated reports include detailed improvement priorities, impact assessment, and implementation guidance
✓ Quality standards established for ongoing documentation enhancement and maintenance
✓ Accessibility and inclusivity considerations properly evaluated and addressed
✓ No false positives or legitimate content incorrectly identified as needing improvement`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskIdeaGenerator: {
		Type:        TaskIdeaGenerator,
		Category:    CategoryOptions,
		Name:        "Idea Generator",
		Description: "Systematically generate and prioritize improvement ideas for codebase evolution and optimization",
		Scope:       "Strategic Innovation - Continuous Improvement and Enhancement Planning",
		DetailedInstructions: `1. Analyze current codebase, architecture, and development practices for potential improvement opportunities
   2. Review project metrics, user feedback, and operational data to identify pain points and bottlenecks
   3. Evaluate emerging technologies, industry trends, and best practices that could benefit the project
   4. Assess team productivity patterns, tooling effectiveness, and development workflow efficiency
   5. Identify technical debt, architectural smells, and code quality issues that warrant attention
   6. Analyze performance metrics, scalability constraints, and resource utilization patterns
   7. Review security posture, compliance requirements, and privacy considerations for enhancement opportunities
   8. Evaluate documentation quality, knowledge sharing practices, and team collaboration effectiveness
   9. Generate diverse improvement ideas spanning technical, operational, security, and user experience domains
   10. Prioritize ideas based on impact potential, feasibility, resource requirements, and strategic alignment
   11. Create detailed proposals for promising ideas including implementation approaches and expected benefits

   Idea generation focus areas:
   - Technical improvements including performance optimization, scalability enhancements, and code quality
   - Operational efficiency gains through automation, process improvements, and tooling enhancements
   - Security and compliance improvements addressing vulnerabilities and regulatory requirements
   - User experience enhancements for better usability and accessibility
   - Team productivity improvements through better tooling, processes, and collaboration practices
   - Documentation and knowledge management enhancements for better onboarding and maintenance
   - Architecture modernization and refactoring opportunities for long-term sustainability`,
		AcceptanceCriteria: `✓ Comprehensive improvement idea generation completed with diverse and actionable suggestions
✓ All generated ideas properly categorized and prioritized by impact potential and feasibility
✓ Technical debt and opportunity areas clearly identified with specific improvement recommendations
✓ Strategic alignment verified for ideas that support long-term project goals and objectives
✓ Generated reports include detailed proposal outlines with implementation approaches and expected benefits
✓ Prioritization framework established for evaluating and selecting improvement initiatives
✓ Ideas validated for practicality and alignment with available resources and timeline constraints
✓ No duplicate or overly generic suggestions generated without specific implementation value`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskTechDebtClassify: {
		Type:        TaskTechDebtClassify,
		Category:    CategoryOptions,
		Name:        "Tech-Debt Classifier",
		Description: "Systematically identify, classify, and prioritize technical debt across the codebase for strategic remediation planning",
		Scope:       "Technical Debt Management - Debt Identification and Strategic Prioritization",
		DetailedInstructions: `1. Scan codebase to identify various forms of technical debt including architectural, code quality, and process debt
   2. Classify technical debt into categories such as code smells, architectural flaws, testing gaps, documentation deficiencies, and process inefficiencies
   3. Evaluate each debt item based on impact severity, risk level, and potential consequences of inaction
   4. Assess the urgency of remediation based on business impact, system stability, and future development constraints
   5. Analyze debt accumulation patterns and identify root causes of recurring technical debt issues
   6. Review debt items against strategic priorities and long-term project objectives for alignment
   7. Prioritize debt items using established frameworks considering factors like cost of remediation, business impact, and risk exposure
   8. Create detailed debt profiles including description, impact assessment, remediation complexity, and estimated effort
   9. Generate debt portfolio reports showing total debt volume, distribution by category, and prioritization hierarchy
   10. Establish tracking mechanisms to monitor debt reduction progress and identify new debt emergence
   11. Create actionable remediation plans with specific milestones, resource requirements, and success metrics

   Technical debt classification criteria:
   - Code quality debt (code smells, duplication, poor design patterns)
   - Architecture debt (tight coupling, poor modularity, scalability issues)
   - Testing debt (insufficient test coverage, flaky tests, missing test scenarios)
   - Documentation debt (missing/wrong documentation, outdated guides)
   - Process debt (inadequate code review practices, poor change management)
   - Infrastructure debt (outdated tooling, inefficient deployment processes)
   - Security debt (vulnerabilities, outdated dependencies, compliance gaps)`,
		AcceptanceCriteria: `✓ Comprehensive technical debt identification completed across entire codebase with accurate classification
✓ All debt items properly categorized and prioritized by impact severity and risk level
✓ Detailed debt profiles generated with comprehensive impact assessments and remediation requirements
✓ Debt prioritization aligned with strategic business objectives and project constraints
✓ Generated reports include debt portfolio summary, category distribution, and remediation roadmap
✓ Tracking system established for monitoring debt reduction progress and new debt emergence
✓ Remediation plans provided with specific milestones, resource requirements, and success metrics
✓ No false positives or legitimate code quality issues incorrectly classified as technical debt`,
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskWhyAnnotator: {
		Type:            TaskWhyAnnotator,
		Category:        CategoryOptions,
		Name:            "Why Does This Exist Annotator",
		Description:     "Document the purpose of unclear code",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskEdgeCaseEnum: {
		Type:            TaskEdgeCaseEnum,
		Category:        CategoryOptions,
		Name:            "Edge-Case Enumerator",
		Description:     "Enumerate potential edge cases",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskErrorMsgImprove: {
		Type:            TaskErrorMsgImprove,
		Category:        CategoryOptions,
		Name:            "Error-Message Improver",
		Description:     "Suggest better error messages",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskSLOSuggester: {
		Type:            TaskSLOSuggester,
		Category:        CategoryOptions,
		Name:            "SLO/SLA Candidate Suggester",
		Description:     "Suggest SLO/SLA candidates",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskUXCopySharpener: {
		Type:            TaskUXCopySharpener,
		Category:        CategoryOptions,
		Name:            "UX Copy Sharpener",
		Description:     "Improve user-facing text",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskA11yLint: {
		Type:            TaskA11yLint,
		Category:        CategoryOptions,
		Name:            "Accessibility Linting",
		Description:     "Non-checkbox accessibility analysis",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskServiceAdvisor: {
		Type:            TaskServiceAdvisor,
		Category:        CategoryOptions,
		Name:            "Should This Be a Service Advisor",
		Description:     "Analyze service boundary decisions",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 168 * time.Hour,
	},
	TaskOwnershipBoundary: {
		Type:            TaskOwnershipBoundary,
		Category:        CategoryOptions,
		Name:            "Ownership Boundary Suggester",
		Description:     "Suggest code ownership boundaries",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskOncallEstimator: {
		Type:            TaskOncallEstimator,
		Category:        CategoryOptions,
		Name:            "Oncall Load Estimator",
		Description:     "Estimate oncall load from code changes",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},

	// Category 4: "I tried it safely"
	TaskMigrationRehearsal: {
		Type:            TaskMigrationRehearsal,
		Category:        CategorySafe,
		Name:            "Migration Rehearsal Runner",
		Description:     "Rehearse migrations without side effects",
		CostTier:        CostVeryHigh,
		RiskLevel:       RiskHigh,
		DefaultInterval: 336 * time.Hour,
	},
	TaskContractFuzzer: {
		Type:            TaskContractFuzzer,
		Category:        CategorySafe,
		Name:            "Integration Contract Fuzzer",
		Description:     "Fuzz test integration contracts",
		CostTier:        CostVeryHigh,
		RiskLevel:       RiskHigh,
		DefaultInterval: 336 * time.Hour,
	},
	TaskGoldenPath: {
		Type:            TaskGoldenPath,
		Category:        CategorySafe,
		Name:            "Golden-Path Recorder",
		Description:     "Record golden path test scenarios",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 336 * time.Hour,
	},
	TaskPerfProfile: {
		Type:            TaskPerfProfile,
		Category:        CategorySafe,
		Name:            "Performance Profiling Runs",
		Description:     "Run performance profiling",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 336 * time.Hour,
	},
	TaskAllocationProfile: {
		Type:            TaskAllocationProfile,
		Category:        CategorySafe,
		Name:            "Allocation/Hot-Path Profiling",
		Description:     "Profile memory allocation and hot paths",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 336 * time.Hour,
	},

	// Category 5: "Here's the map"
	TaskVisibilityInstrument: {
		Type:            TaskVisibilityInstrument,
		Category:        CategoryMap,
		Name:            "Visibility Instrumentor",
		Description:     "Instrument code for observability",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 168 * time.Hour,
	},
	TaskRepoTopology: {
		Type:            TaskRepoTopology,
		Category:        CategoryMap,
		Name:            "Repo Topology Visualizer",
		Description:     "Visualize repository structure",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskPermissionsMapper: {
		Type:            TaskPermissionsMapper,
		Category:        CategoryMap,
		Name:            "Permissions/Auth Surface Mapper",
		Description:     "Map permissions and auth surfaces",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskDataLifecycle: {
		Type:            TaskDataLifecycle,
		Category:        CategoryMap,
		Name:            "Data Lifecycle Tracer",
		Description:     "Trace data lifecycle through the system",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskFeatureFlagMonitor: {
		Type:            TaskFeatureFlagMonitor,
		Category:        CategoryMap,
		Name:            "Feature Flag Lifecycle Monitor",
		Description:     "Monitor feature flag usage and lifecycle",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskCISignalNoise: {
		Type:            TaskCISignalNoise,
		Category:        CategoryMap,
		Name:            "CI Signal-to-Noise Scorer",
		Description:     "Score CI signal vs noise ratio",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},
	TaskHistoricalContext: {
		Type:            TaskHistoricalContext,
		Category:        CategoryMap,
		Name:            "Historical Context Summarizer",
		Description:     "Summarize historical context of code",
		CostTier:        CostMedium,
		RiskLevel:       RiskLow,
		DefaultInterval: 168 * time.Hour,
	},

	// Category 6: "For when things go sideways"
	TaskRunbookGen: {
		Type:            TaskRunbookGen,
		Category:        CategoryEmergency,
		Name:            "Runbook Generator",
		Description:     "Generate operational runbooks",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 720 * time.Hour,
	},
	TaskRollbackPlan: {
		Type:            TaskRollbackPlan,
		Category:        CategoryEmergency,
		Name:            "Rollback Plan Generator",
		Description:     "Generate rollback plans for changes",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 720 * time.Hour,
	},
	TaskPostmortemGen: {
		Type:            TaskPostmortemGen,
		Category:        CategoryEmergency,
		Name:            "Incident Postmortem Draft Generator",
		Description:     "Draft incident postmortem documents",
		CostTier:        CostHigh,
		RiskLevel:       RiskMedium,
		DefaultInterval: 720 * time.Hour,
	},
}

// GetDefinition returns the definition for a task type.
func GetDefinition(taskType TaskType) (TaskDefinition, error) {
	def, ok := registry[taskType]
	if !ok {
		return TaskDefinition{}, fmt.Errorf("unknown task type: %s", taskType)
	}
	return def, nil
}

// GetCostEstimate returns the estimated token cost range for a task type.
func GetCostEstimate(taskType TaskType) (min, max int, err error) {
	def, err := GetDefinition(taskType)
	if err != nil {
		return 0, 0, err
	}
	min, max = def.EstimatedTokens()
	return min, max, nil
}

// GetTasksByCategory returns all task definitions in a category.
func GetTasksByCategory(category TaskCategory) []TaskDefinition {
	var tasks []TaskDefinition
	for _, def := range registry {
		if def.Category == category {
			tasks = append(tasks, def)
		}
	}
	return tasks
}

// GetTasksByCostTier returns all task definitions with a given cost tier.
func GetTasksByCostTier(tier CostTier) []TaskDefinition {
	var tasks []TaskDefinition
	for _, def := range registry {
		if def.CostTier == tier {
			tasks = append(tasks, def)
		}
	}
	return tasks
}

// GetTasksByRiskLevel returns all task definitions with a given risk level.
func GetTasksByRiskLevel(risk RiskLevel) []TaskDefinition {
	var tasks []TaskDefinition
	for _, def := range registry {
		if def.RiskLevel == risk {
			tasks = append(tasks, def)
		}
	}
	return tasks
}

// AllTaskTypes returns all registered task types.
func AllTaskTypes() []TaskType {
	types := make([]TaskType, 0, len(registry))
	for t := range registry {
		types = append(types, t)
	}
	return types
}

// AllDefinitions returns all registered task definitions.
func AllDefinitions() []TaskDefinition {
	defs := make([]TaskDefinition, 0, len(registry))
	for _, def := range registry {
		defs = append(defs, def)
	}
	return defs
}

// DefaultDisabledTaskTypes returns task types that are disabled by default
// and require explicit opt-in via the tasks.enabled config list.
func DefaultDisabledTaskTypes() []TaskType {
	var types []TaskType
	for _, def := range registry {
		if def.DisabledByDefault {
			types = append(types, def.Type)
		}
	}
	return types
}

// AllDefinitionsSorted returns all registered task definitions sorted by
// Category first, then by Name within each category. This provides stable,
// deterministic ordering for CLI output.
func AllDefinitionsSorted() []TaskDefinition {
	defs := AllDefinitions()
	slices.SortFunc(defs, func(a, b TaskDefinition) int {
		if c := cmp.Compare(a.Category, b.Category); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return defs
}

// RegisterCustom registers a custom task definition. Returns an error if the
// type is already registered (built-in or custom).
func RegisterCustom(def TaskDefinition) error {
	if _, exists := registry[def.Type]; exists {
		return fmt.Errorf("task type %q already registered", def.Type)
	}
	registry[def.Type] = def
	customTypes[def.Type] = true
	return nil
}

// UnregisterCustom removes a custom task type. Built-in types are not affected.
func UnregisterCustom(taskType TaskType) {
	if customTypes[taskType] {
		delete(registry, taskType)
		delete(customTypes, taskType)
	}
}

// IsCustom reports whether a task type was registered via RegisterCustom.
func IsCustom(taskType TaskType) bool {
	return customTypes[taskType]
}

// ClearCustom removes all custom task types from the registry.
func ClearCustom() {
	for t := range customTypes {
		delete(registry, t)
	}
	customTypes = map[TaskType]bool{}
}

// Task represents a unit of work for an AI agent.
type Task struct {
	ID          string
	Title       string
	Description string
	Priority    int
	Type        TaskType // Optional: links to a TaskDefinition
	// TODO: Add more fields (labels, assignee, source, etc.)
}

// Queue holds tasks to be processed.
type Queue struct {
	// TODO: Add fields
}

// NewQueue creates an empty task queue.
func NewQueue() *Queue {
	// TODO: Implement
	return &Queue{}
}

// Add queues a task.
func (q *Queue) Add(t Task) {
	// TODO: Implement
}

// Next returns the highest priority task.
func (q *Queue) Next() *Task {
	// TODO: Implement
	return nil
}
