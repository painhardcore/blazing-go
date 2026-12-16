`Merge` does quadratic work twice. It scans the growing output to check each event for a duplicate ID, then uses selection sort, which scans the remaining output for every position—even if the events are already in order. With 100,000 events per collector and all IDs distinct, each phase makes about **20 billion comparisons**, for about **40 billion total**. Duplicate IDs reduce the output size and can end individual ID scans early, so the actual count depends on the data. Duplicate scan · Selection sort

I benchmarked the unchanged `Merge` with the repository’s synthetic event generator at three smaller sizes, with five runs per size.

| Events per collector | Median time per merge | Range |
|---:|---:|---:|
| 2,500 | 10.8 ms | 10.1–11.6 ms |
| 5,000 | 41.8 ms | 36.9–43.7 ms |
| 10,000 | 159.9 ms | 149.9–194.2 ms |

Doubling the input took about **3.8–3.9×** as long, consistent with quadratic growth. Extrapolating the last row gives roughly **16 seconds** at 100,000 events per collector on this machine with the same synthetic distribution. I did not run the full-size case. A CPU profile during a slow production merge, paired with the number of unique IDs, would show how much of the reported minutes is spent in each loop.

The repository is unchanged.