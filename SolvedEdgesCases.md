- `Dead node Problem in replication Pipeline` --> `Solved Via Giving the upload report to the master and master will Again Schedule the upload to other nodes.`

- if Master Crashes then we can lost the info that which Agent is holding which Chunks => Periodically send the Block report on start up and after 30 minutes.
 
