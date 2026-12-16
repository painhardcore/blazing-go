`Merge` is slow because it does **two quadratic scans** in merge.go:

- For every input event, it scans the output accumulated so far to find duplicate IDs.
- Then it selection-sorts the entire output by time and ID.

With about 100,000 events per collector, that means billions of comparisons. The existing benchmark data generator has duplicates, but the code still grows roughly quadratically at smaller sizes.

I measured the unmodified implementation using inputs generated like the benchmark:

| Events per collector | Average `Merge` time |
|---:|---:|
| 250 | 176 µs |
| 500 | 519 µs |
| 1,000 | 2.03 ms |
| 2,000 | 6.53 ms |

These small runs show the rapid growth; I did not run the very slow production-size case. Extrapolating the 1,000-event result quadratically to 100,000 gives roughly **200 seconds**. That is an estimate, not a production measurement; the actual time depends on duplicate rates and hardware.

The code inspection and scaling measurements support the cause. I didn’t collect a CPU profile, so I can’t apportion the time precisely between duplicate detection and sorting. The repository is unchanged.