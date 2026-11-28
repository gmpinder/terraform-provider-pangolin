# Raw UDP proxy resource.
resource "pangolin_resource" "example" {
  org_id     = "your-org-id"
  name       = "Example Raw UDP Resource"
  mode       = "udp"
  proxy_port = 9998
}
