# Example: Creating a Six Sigma Project

This example demonstrates how to create a new Six Sigma improvement project using the SDK.

## Basic Project Creation

```go
package main

import (
	"context"
	"fmt"

	"github.com/your-org/iso13053/internal/application/dto"
	"github.com/your-org/iso13053/internal/application/usecase"
	"github.com/your-org/iso13053/internal/infrastructure/eventbus"
	"github.com/your-org/iso13053/internal/infrastructure/persistence"
)

func main() {
	// Create dependencies
	projectRepo := persistence.NewInMemoryProjectRepository()
	queryRepo := persistence.NewInMemoryProjectQueryRepository()
	eventBus := eventbus.NewInMemoryEventBus()

	// Create application service
	projectService := usecase.NewProjectService(projectRepo, queryRepo, eventBus)

	// Create a new project
	createReq := dto.CreateProjectRequest{
		Name:    "Customer Satisfaction Improvement",
		Problem: "Customer satisfaction score is at 75%, below target of 90%",
		Goal:    "Achieve 95% customer satisfaction within 6 months",
	}

	project, err := projectService.CreateProject(context.Background(), createReq)
	if err != nil {
		panic(err)
	}

	fmt.Printf("✓ Project created: %s\n", project.ID)
	fmt.Printf("  Name:    %s\n", project.Name)
	fmt.Printf("  Problem: %s\n", project.Problem)
	fmt.Printf("  Goal:    %s\n", project.Goal)
	fmt.Printf("  Phase:   %s\n", project.Phase)
}
```

## Adding Team Members

```go
// Add a Black Belt as Project Leader
	addMemberReq := dto.AddTeamMemberRequest{
		ProjectID: project.ID,
		Name:      "John Smith",
		Role:      "Black Belt",
		RACIRole:  "RESPONSIBLE",
	}

	member, err := projectService.AddTeamMember(context.Background(), addMemberReq)
	if err != nil {
		panic(err)
	}

	fmt.Printf("✓ Team member added: %s\n", member.Name)
```

## Defining CTQ Characteristics

```go
// Add CTQ: Response Time
	ctq1Req := dto.CreateCTQRequest{
		ProjectID: project.ID,
		Name:      "Response Time",
		Target:    "24 hours",
		UOM:       "hours",
		LowerSpec: float64Ptr(0),
		UpperSpec: float64Ptr(24),
	}

	ctq1, err := projectService.AddCTQ(context.Background(), ctq1Req)
	if err != nil {
		panic(err)
	}

// Add CTQ: Resolution Rate
	ctq2Req := dto.CreateCTQRequest{
		ProjectID: project.ID,
		Name:      "Resolution Rate",
		Target:    "95%",
		UOM:       "percent",
	}

	ctq2, err := projectService.AddCTQ(context.Background(), ctq2Req)
	if err != nil {
		panic(err)
	}

	fmt.Printf("✓ CTQs added: %s, %s\n", ctq1.Name, ctq2.Name)
}

// Helper function
func float64Ptr(v float64) *float64 {
	return &v
}
```

## Creating SIPOC Diagram

```go
// Define SIPOC for the process
	sipocReq := dto.CreateSIPOCRequest{
		ProjectID: project.ID,
		Suppliers: []string{"Customer Support System", "IT Department"},
		Inputs:    []string{"Customer Tickets", "Service Requests", "System Logs"},
		Process:   "Receive → Categorize → Assign → Resolve → Close",
		Outputs:   []string{"Resolved Tickets", "Closed Tickets", "Escalated Tickets"},
		Customers: []string{"End Customers", "Management Team", "Quality Team"},
	}

	sipoc, err := projectService.SetSIPOC(context.Background(), sipocReq)
	if err != nil {
		panic(err)
	}

	fmt.Printf("✓ SIPOC defined with %d suppliers, %d customers\n",
		len(sipoc.Suppliers), len(sipoc.Customers))
```

## Listing Projects

```go
// List all projects
	listReq := dto.ListProjectsRequest{
		Page:    1,
		PageSize: 20,
	}

	response, err := projectService.ListProjects(context.Background(), listReq)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Found %d project(s):\n", response.Total)
	for _, proj := range response.Projects {
		fmt.Printf("  • %s: %s (%s)\n", proj.ID, proj.Name, proj.Phase)
	}
}
```

## CLI Usage

You can also use the CLI to create projects:

```bash
# Create a new project
./iso13053 project create \
  --name "Customer Satisfaction Improvement" \
  --problem "Customer satisfaction at 75%, target is 90%" \
  --goal "Achieve 95% satisfaction in 6 months"

# Add team member
./iso13053 project team <project-id> \
  --name "John Smith" \
  --role "Black Belt" \
  --raci "RESPONSIBLE"

# Add CTQ
./iso13053 project ctq <project-id> \
  --name "Response Time" \
  --target "24 hours" \
  --uom "hours" \
  --lower 0 \
  --upper 24

# Set SIPOC
./iso13053 project sipoc <project-id> \
  --suppliers "Support System,IT Dept" \
  --inputs "Tickets,Requests,Logs" \
  --process "Receive→Categorize→Assign→Resolve→Close" \
  --outputs "Resolved,Closed,Escalated" \
  --customers "Customers,Management,Quality"

# List projects
./iso13053 project list

# Get project details
./iso13053 project get <project-id>
```

## Next Steps

After creating a project and defining basic elements:

1. **Move to Measure Phase**: Collect baseline data for CTQ characteristics
2. **Record Measurements**: Track performance over time
3. **Analyze Data**: Identify root causes using statistical tools
4. **Implement Solutions**: Apply improvements based on analysis
5. **Control Process**: Monitor and maintain gains

See other examples for:
- [Recording Measurements](./examples/measurement.md)
- [Process Capability Analysis](./examples/capability.md)
- [DMAIC Phase Transitions](./examples/phase-transitions.md)
