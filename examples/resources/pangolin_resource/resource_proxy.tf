resource "pangolin_resource" "example" {
  org_id                 = "your-org-id"
  name                   = "Example Raw TCP Resource"
  mode                   = "tcp"
  proxy_port             = 9999
  proxy_protocol         = true
  proxy_protocol_version = 2
}
