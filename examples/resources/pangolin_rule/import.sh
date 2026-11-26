# Import the parent resource first, then the rule as <parent resource id>/<rule id>.
terraform import pangolin_resource.example 22
terraform import pangolin_rule.example "22/1"
