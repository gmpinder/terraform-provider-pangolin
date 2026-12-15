# Import an existing Integration API key by its apiKeyId (the id shown in the
# dashboard and returned by the org key listing). The plaintext `api_key` is
# never returned after creation, so an imported key records it as null.
terraform import pangolin_api_key.example a1b2c3d4e5f6g7h8i