# Fork validation filtered coverage

Fork validation with `--go-junit-bin` must produce both
`projects/target/test/coverage.out` and
`projects/target/test/coverage.filtered.out`.

The raw profile is the Sonar input, matching the Jenkins coverage data flow.
Sonar applies the exclusions in the trusted `sonar-project.properties`.
The filtered profile uses those same `sonar.exclusions`; creating it does not
apply the local statement or changed-line coverage thresholds.

Both profiles must be nonempty on each validation runner. The combined fork
artifact hashes both Linux profiles, but only the raw Windows and macOS
profiles under `windows/` and `darwin/`. The same manifest also hashes Go test
JSON from each OS and the Linux Go JUnit, frontend JUnit and LCOV, and desktop
app JUnit before the trusted SonarCloud consumer accepts the artifact.
Local test mode continues to use the filtered profile for its coverage gates.
