# 6. The Kubernetes controller uses the HTTP API

The controller watches the custom resources and writes them through the HTTP API, with a key of scope `operator`. It has no access to the database.

There is one set of rules, in the API, whatever the source of the configuration. The controller stays small, and Postier runs without Kubernetes.

A resource written by the controller is marked `managedBy: kubernetes`, and the API refuses other keys that try to change it (409). Otherwise the controller would undo the change some time later, without a word.
