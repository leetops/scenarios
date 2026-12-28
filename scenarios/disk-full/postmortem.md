**What happened.** The log of the order service grew until it filled the data disk. Deleting it removed its name, but the service still had the file open, so the system kept its content and its space.

**How to see it.** `df` reported a full disk while `du` found almost nothing. `lsof +L1` lists the open files without a name, with the process that holds them.

**The fix.** Close the file by restarting the service: `service orders restart`. If it cannot be restarted, empty the file through the process: `truncate -s 0 /proc/<pid>/fd/<number>`.

**Prevention.** Rotate the logs with a size limit, and set an alert before the disk is full. To make room in an emergency, empty a log that is in use instead of deleting it.
