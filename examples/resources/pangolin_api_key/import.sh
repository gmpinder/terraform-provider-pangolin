# Import an existing Integration API key by its apiKeyId (the id shown in the
# dashboard and returned by the org key listing). The bearer token is never
# returned after creation, so an imported key records `api_key` null and
# yields no usable bearer: mint a new key for programmatic access instead.
terraform import pangolin_api_key.example a1b2c3d4e5f6g7h8i