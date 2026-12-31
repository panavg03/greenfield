```bash
#!/bin/bash
set -u

# Move to the project directory
cd "$HOME/PATH_TO_YOUR_DIRECTORY" || exit 1

# Run the application periodically
while true; do
    echo "[$(date)] Starting Greenfield" >> tracker.log

    ./greenfield >> tracker.log 2>&1
    STATUS=$?

    echo "[$(date)] Execution completed with status $STATUS" >> tracker.log

    # Wait before the next execution
    sleep 3600
done
```