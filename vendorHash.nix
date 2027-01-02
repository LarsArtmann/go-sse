# Go vendor hashes for the two buildGoModule checks (flake.nix imports this).
#
# They are independent: the root module and `ssetest/` resolve different
# go.mod graphs (ssetest is its own module), so their vendored module sets —
# and therefore FOD hashes — differ. `sseparse/` has ZERO third-party
# requires (guarded by TestModuleStaysZeroDependency), so its check carries
# no vendorHash at all.
#
# Recompute after ANY go.mod/go.sum change or a change to the replaced parent
# tree: set the value to lib.fakeHash, run `nix build`, copy the hash
# `nix` reports. `buildflow -s nix-hash-fix --fix` does the same job.
{
  # `nix build .#checks.x86_64-linux.build`
  root = "sha256-i3ALaSvW8SB3mykMfmvxhNteMiciUjfO9OmuaK+0BMc=";
  # `nix build .#checks.x86_64-linux.build-ssetest`
  ssetest = "sha256-VjhWYe7Ls1kphLrJt09iBAYVrfmmrL0S4X6tL6ZOBho=";
}
