# Open questions

## Post-commit recovery

The catalog commits before tools/SDK projection and shortcut reconciliation.
If the process is interrupted or a side effect fails, the active installation
remains changed. Decide during the installation-command implementation whether
SLT needs a durable dirty-reconcile marker, retry-on-next-start behavior, or
explicit recovery command.

Real shortcut create/remove/retarget behavior is out of scope for this feature
(plan Step 14); recovery design for shortcut side effects belongs with that
separate shortcuts work once the stub is replaced.
