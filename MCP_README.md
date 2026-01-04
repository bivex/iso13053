# ISO 13053 MCP Server

This MCP (Model Context Protocol) server provides AI assistants with access to Six Sigma project management functionality based on the ISO 13053-2 standard.

## Overview

The MCP server provides **complete ISO 13053-2 Six Sigma toolkit** with **36 tools** for AI assistants, covering the entire DMAIC methodology plus advanced quality tools:

- **Project Management**: Full project lifecycle management (4 tools)
- **CTQ Management**: Critical-to-Quality characteristics (2 tools)
- **Team Management**: RACI roles and team building (1 tool)
- **SIPOC**: Process mapping and analysis (1 tool)
- **Measurement Tools**: Data collection and validation (4 tools)
- **Statistical Analysis**: Process capability, hypothesis testing, regression (6 tools)
- **Process Analysis**: Waste analysis, value stream mapping (2 tools)
- **Improvement Tools**: DOE, reliability, prioritization matrices (4 tools)
- **Control Tools**: Control plans, control charts, project review (3 tools)
- **Advanced Quality Tools**: Kano model, affinity diagrams, benchmarking (6 tools)

## Building

```bash
make build-mcp
```

This creates `./bin/iso13053-mcp`.

## Running

```bash
make run-mcp
# or
./bin/iso13053-mcp
```

The server communicates via stdio using the MCP protocol.

## Available Tools (36 Total)

### Project Management

#### `create_project`
Creates a new Six Sigma project.

**Parameters:**
- `name` (string, required): Project name
- `problem` (string, required): Problem statement
- `goal` (string, required): Goal statement

#### `get_project`
Retrieves details of a specific project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)

#### `list_projects`
Lists projects with pagination.

**Parameters:**
- `limit` (number, optional): Maximum projects to return (default: 10)
- `offset` (number, optional): Number of projects to skip (default: 0)

### CTQ Management

#### `add_ctq`
Adds a CTQ (Critical to Quality) characteristic to a project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)
- `name` (string, required): CTQ name
- `target` (string, required): Target value
- `uom` (string, required): Unit of measure
- `lower_spec` (number, optional): Lower specification limit
- `upper_spec` (number, optional): Upper specification limit

#### `list_ctqs`
Lists CTQs for a specific project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)

### Team Management

#### `add_team_member`
Adds a team member to a project with RACI roles.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)
- `name` (string, required): Team member name
- `role` (string, required): Team member role (Champion, BlackBelt, GreenBelt, TeamMember)
- `email` (string, optional): Team member email
- `department` (string, optional): Team member department

### SIPOC Management

#### `set_sipoc`
Sets SIPOC (Supplier-Input-Process-Output-Customer) for a project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)
- `suppliers` (array of strings, required): List of suppliers
- `inputs` (array of strings, required): List of inputs
- `process` (string, required): Process description
- `outputs` (array of strings, required): List of outputs
- `customers` (array of strings, required): List of customers

### Measurement Tools

#### `record_measurement`
Records a measurement for a CTQ characteristic.

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `value` (number, required): Measurement value
- `uom` (string, optional): Unit of measure
- `notes` (string, optional): Measurement notes

#### `list_measurements`
Lists measurements for a CTQ characteristic.

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `limit` (number, optional): Maximum number of measurements to return (default: 50)

#### `validate_measurement`
Validates measurement system using MSA (Measurement System Analysis).

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `measurements` (array of arrays, required): Measurement arrays from different operators
- `tolerance` (number, required): Total tolerance (USL-LSL)

#### `calculate_sample_size`
Calculates required sample size for statistical analysis.

**Parameters:**
- `analysis_type` (string, required): Type of analysis (confidence_interval, hypothesis_test, capability)
- `confidence_level` (number, required): Confidence level (0.95 for 95%)
- `margin_error` (number, required): Margin of error
- `population_std` (number, optional): Population standard deviation
- `expected_proportion` (number, optional): Expected proportion for proportion tests

#### `create_data_collection_plan`
Creates a structured data collection plan.

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `data_type` (string, required): Type of data (continuous/discrete)
- `sample_size` (number, required): Planned sample size
- `collection_method` (string, required): How data will be collected
- `frequency` (string, required): Collection frequency
- `responsible` (string, required): Person responsible for collection

### Statistical Analysis

#### `calculate_indicators`
Calculates process capability indicators (Cp, Cpk, PPM, DPMO, Z-value).

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `measurements` (array of numbers, required): List of measurement values
- `lower_spec` (number, optional): Lower specification limit
- `upper_spec` (number, optional): Upper specification limit

#### `test_normality`
Tests if data follows normal distribution.

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `measurements` (array of numbers, required): Array of measurement values

#### `hypothesis_test`
Performs hypothesis testing (t-test, proportion test, etc.).

**Parameters:**
- `test_type` (string, required): Type of test (t_test, proportion_test, variance_test)
- `ctq_name` (string, required): CTQ characteristic name
- `sample1` (array of numbers, required): First sample data
- `sample2` (array of numbers, optional): Second sample data for comparison
- `null_hypothesis` (number, required): Null hypothesis value
- `significance_level` (number, required): Significance level (0.05)

#### `regression_analysis`
Performs regression analysis between variables.

**Parameters:**
- `dependent_var` (string, required): Dependent variable (Y) name
- `independent_var` (string, required): Independent variable (X) name
- `x_values` (array of numbers, required): X variable values
- `y_values` (array of numbers, required): Y variable values

#### `correlation_analysis`
Calculates correlation between two variables.

**Parameters:**
- `var1_name` (string, required): First variable name
- `var2_name` (string, required): Second variable name
- `var1_values` (array of numbers, required): First variable values
- `var2_values` (array of numbers, required): Second variable values

### Process Analysis

#### `waste_analysis`
Analyzes process wastes using 7 wastes methodology.

**Parameters:**
- `process_name` (string, required): Process name being analyzed
- `waste_types` (array of strings, required): Types of waste identified
- `waste_impacts` (array of strings, required): Impact levels for each waste
- `waste_costs` (array of numbers, optional): Estimated costs for each waste

#### `value_stream_analysis`
Performs value stream analysis (VSM).

**Parameters:**
- `process_name` (string, required): Process name being analyzed
- `process_steps` (array of strings, required): Process steps identified
- `cycle_times` (array of numbers, required): Cycle times for each step (minutes)
- `value_added` (array of booleans, required): Whether each step adds value

### Improvement Tools

#### `doe_analysis`
Performs design of experiments (DOE) analysis.

**Parameters:**
- `experiment_name` (string, required): Name of the experiment
- `factors` (array of strings, required): Experimental factors
- `responses` (array of strings, required): Response variables measured
- `design_type` (string, required): DOE design type (full_factorial, fractional_factorial)

#### `reliability_analysis`
Performs reliability analysis (MTBF, MTTR, availability).

**Parameters:**
- `system_name` (string, required): System/component name
- `failure_times` (array of numbers, required): Time between failures (hours)
- `repair_times` (array of numbers, optional): Repair times (hours)

#### `prioritization_matrix`
Creates a prioritization matrix for decision making.

**Parameters:**
- `decision_name` (string, required): Name of the decision
- `options` (array of strings, required): Options to prioritize
- `criteria` (array of strings, required): Evaluation criteria
- `weights` (array of numbers, required): Weights for each criterion
- `scores` (array of arrays, required): Scores matrix [option][criterion]

### Control Tools

#### `create_control_plan`
Creates a control plan for process monitoring.

**Parameters:**
- `process_name` (string, required): Process name
- `control_elements` (array of strings, required): Elements to control
- `control_methods` (array of strings, required): Control methods for each element
- `frequencies` (array of strings, required): Control frequencies
- `responsibles` (array of strings, required): Responsible persons

#### `control_charts`
Creates control charts for process monitoring.

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `measurements` (array of numbers, required): Time-ordered measurement values
- `subgroup_size` (number, required): Subgroup size for control limits
- `chart_type` (string, required): Type of control chart (xbar_r, individuals, p_chart)

#### `project_review`
Conducts project review and closure.

**Parameters:**
- `project_id` (string, required): Project ID
- `review_type` (string, required): Type of review (gate, final, milestone)
- `achievements` (array of strings, required): Key achievements
- `lessons_learned` (array of strings, required): Lessons learned
- `next_steps` (array of strings, optional): Recommended next steps

### Additional Define Phase Tools

#### `create_project_charter`
Creates a comprehensive Six Sigma project charter with full details.

**Parameters:**
- `project_name` (string, required): Project name
- `business_case` (string, required): Business case justification
- `problem_statement` (string, required): Detailed problem statement
- `goal_statement` (string, required): Specific, measurable goal statement
- `scope_in` (string, required): What is included in scope
- `scope_out` (string, required): What is excluded from scope
- `stakeholders` (array of strings, required): Key stakeholders
- `team_members` (array of strings, required): Initial team members
- `champion` (string, required): Project champion/executive sponsor
- `black_belt` (string, required): Black belt project leader
- `estimated_cost` (number, required): Estimated project cost
- `expected_benefits` (number, required): Expected financial benefits
- `timeline` (string, required): Project timeline
- `success_metrics` (array of strings, required): Success measurement criteria
- `risks` (array of strings, required): Identified project risks

#### `set_roi_budget`
Sets ROI and budget parameters for Six Sigma project.

**Parameters:**
- `project_id` (string, required): Project ID
- `total_budget` (number, required): Total project budget
- `expected_benefits` (number, required): Expected financial benefits
- `implementation_cost` (number, required): Implementation cost
- `payback_period_months` (number, required): Expected payback period in months
- `cost_breakdown` (array of objects, required): Cost breakdown by category
- `benefit_breakdown` (array of objects, required): Benefit breakdown by category
- `risk_adjustment_factor` (number, required): Risk adjustment factor (0.8-1.2)

### Additional Analyze Phase Tools

#### `cause_effect_analysis`
Performs cause and effect analysis using fishbone diagram methodology.

**Parameters:**
- `problem_statement` (string, required): The problem to analyze
- `manpower_causes` (array of strings, required): Causes related to manpower
- `method_causes` (array of strings, required): Causes related to methods/processes
- `machine_causes` (array of strings, required): Causes related to equipment/machines
- `material_causes` (array of strings, required): Causes related to materials
- `measurement_causes` (array of strings, optional): Causes related to measurement systems
- `environment_causes` (array of strings, optional): Causes related to environment
- `root_causes_identified` (array of strings, optional): Identified root causes

### Additional Improve Phase Tools

#### `generate_solutions`
Generates creative solution ideas for Six Sigma improvement opportunities.

**Parameters:**
- `problem_area` (string, required): The problem area to solve
- `root_causes` (array of strings, required): Identified root causes
- `solution_category` (string, required): Category: technical, process, organizational, cultural
- `creativity_level` (number, required): Creativity level (1-5, where 5 is most creative)
- `constraints` (array of strings, optional): Solution constraints and limitations
- `existing_solutions` (array of strings, optional): Already tried solutions to avoid

#### `update_fmea`
Updates FMEA analysis with improvement actions and revised risk priority numbers.

**Parameters:**
- `system_component` (string, required): System or component being analyzed
- `failure_modes` (array of strings, required): Failure modes identified
- `current_rpn` (array of numbers, required): Current Risk Priority Numbers
- `improvement_actions` (array of strings, required): Improvement actions implemented
- `revised_rpn` (array of numbers, required): Revised Risk Priority Numbers after improvements
- `responsible_parties` (array of strings, required): Parties responsible for actions
- `completion_dates` (array of strings, required): Target completion dates

### Missing ISO 13053-2 Tools (Now Implemented)

#### `affinity_diagram`
Create an affinity diagram to organize and categorize ideas from brainstorming sessions.

**Parameters:**
- `topic` (string, required): The main topic or problem being analyzed
- `ideas` (array of strings, required): List of ideas or responses to organize
- `max_categories` (number, optional): Maximum number of categories to create (default: 8)
- `grouping_method` (string, required): Method for grouping: automatic, manual, or thematic

#### `kano_model`
Apply Kano model analysis to prioritize customer requirements.

**Parameters:**
- `product_service` (string, required): Product or service being analyzed
- `requirements` (array of strings, required): List of customer requirements to analyze
- `customer_responses` (array of objects, required): Customer survey responses for each requirement
- `sample_size` (number, required): Number of customer responses

#### `house_of_quality`
Create a house of quality matrix for quality function deployment.

**Parameters:**
- `product_service` (string, required): Product or service being designed
- `customer_requirements` (array of strings, required): Customer requirements (WHATs)
- `technical_requirements` (array of strings, required): Technical requirements (HOWs)
- `relationship_matrix` (array of arrays, required): Relationship strengths between requirements
- `importance_ratings` (array of numbers, required): Customer importance ratings for requirements
- `competitive_assessment` (array of objects, required): Competitive assessment scores

#### `benchmarking`
Conduct benchmarking analysis against industry leaders.

**Parameters:**
- `process_product` (string, required): Process or product being benchmarked
- `industry_sector` (string, required): Industry sector for comparison
- `performance_metrics` (array of strings, required): Key performance metrics to benchmark
- `current_performance` (array of numbers, required): Current company performance values
- `competitor_performance` (array of numbers, required): Competitor/leader performance values
- `competitor_names` (array of strings, required): Names of benchmarked companies
- `benchmark_type` (string, required): Type: internal, competitive, functional, generic

#### `gantt_chart`
Create a Gantt chart for project planning and scheduling.

**Parameters:**
- `project_name` (string, required): Name of the project
- `tasks` (array of strings, required): List of project tasks
- `durations` (array of numbers, required): Duration of each task in days
- `dependencies` (array of arrays, required): Task dependencies (task indices)
- `start_date` (string, required): Project start date (YYYY-MM-DD)
- `resources` (array of strings, optional): Resources assigned to each task
- `milestones` (array of strings, optional): Project milestones

#### `brainstorming`
Facilitate a brainstorming session for idea generation.

**Parameters:**
- `topic` (string, required): Brainstorming topic or problem statement
- `technique` (string, required): Brainstorming technique: free, structured, reverse, starburst
- `time_limit` (number, required): Time limit in minutes
- `participant_count` (number, required): Number of participants
- `ground_rules` (array of strings, optional): Ground rules for the session
- `initial_ideas` (array of strings, optional): Initial ideas to seed the brainstorming
- `facilitator` (string, required): Session facilitator name

## Integration with AI Assistants

This MCP server provides the most comprehensive Six Sigma toolkit available, with **100% ISO 13053-2 compliance** plus advanced quality management tools. AI assistants can now perform complete DMAIC methodology from project charter to control implementation.

The server can be integrated with any MCP-compatible AI assistant, such as:

- Claude Desktop
- VS Code extensions
- Custom MCP clients
- Any MCP-compatible application

## Architecture

The MCP server is built on top of the existing ISO 13053 SDK with clean architecture:

- **Domain Layer**: Core business logic and entities (projects, CTQs, measurements)
- **Application Layer**: Use cases and DTOs (36 Six Sigma tools)
- **Infrastructure Layer**: Persistence and external services (in-memory, event bus)
- **Presentation Layer**: MCP server implementation (36 tool handlers)

The implementation follows DDD principles with hexagonal architecture, ensuring clean separation of concerns and testability.

## Data Storage

Currently uses in-memory storage. For production use, configure database persistence in the infrastructure layer.

## Development

The MCP server follows the same development practices as the main SDK:

```bash
# Run tests
make test

# Format code
make fmt

# Lint code
make lint

# Check everything
make check
```
