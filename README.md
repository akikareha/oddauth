# oddauth

This is a basic auth proxy for the web. Use it to add authentication
to a single-user web app that does not have it. By default, `oddauth`
only adds authentication for certain paths.

Copy the `config.yaml.example` file to `config.yaml` to get started.

**proxy.addr** is the address and port `oddauth` is listening on.
This is the address visitors 

**proxy.target** is the address and port `oddauth` forwards its requests to. 

**paths** lists the paths you want to protect with a login. Any path
with a prefix matching one of the entries on the list require basic
authentication. The example provided is suitable for
[Oddμ](https://alexschroeder.ch/view/oddmu/index).

**auth.username** is the only username allowed.

**auth.password-hash** is the hash of the matching password. To get
such a hash, use the `oddauth-passd` utility.
