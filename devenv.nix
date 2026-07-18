{
  pkgs,
  ...
}:

{
  env.GREET = "devenv";

  packages = [
    pkgs.bootdev-cli
  ];

  languages.go.enable = true;

  services.postgres = {
    enable = true;
    package = pkgs.postgresql;
    createDatabase = true;
    initialDatabases = [ { name = "rss"; } ];
    listen_addresses = "localhost";
    port = 5432;
  };
}
