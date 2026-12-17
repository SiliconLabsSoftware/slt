# Fork validation filtered coverage

Fork validation with `--go-junit-bin` must produce both
`projects/target/test/coverage.out` and
`projects/target/test/coverage.filtered.out`.

The raw profile is the Sonar input, matching the Jenkins coverage data flow.
Sonar applies the exclusions in the trusted `sonar-project.properties`.
The filtered profile is a separately hashed fork-report artifact generated
with those same `sonar.exclusions`; creating it does not apply the local
statement or changed-line coverage thresholds.

Both profiles must be nonempty before the fork report manifest is created.
The same fixed manifest also hashes Go test reports, frontend JUnit and LCOV,
and desktop-app JUnit before the trusted SonarCloud consumer accepts it.
Local test mode continues to use the filtered profile for its coverage gates.
