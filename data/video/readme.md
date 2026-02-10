# input video files
These are segment files that will be stored in Redis and requested by clients via the cloud service.

```
❯ python stats.py| column -t -s ,
name                count  total size (MB)  mean size (MB)  std size (MB)
bbb_200segs.csv     201    627.45           3.12            2.25
bbb_4k_new.csv      197    984.44           5.00            3.51
bbb_900segs.csv     901    2749.42          3.05            2.16
bbb_2ksegs.csv      2338   7224.89          3.09            2.19
bbb_small.csv       10     7.09             0.71            0.20
bbb_500segs.csv     501    1502.81          3.00            2.12
lg_4k.csv           46     1476.00          32.09           7.37
bbb_1080p_more.csv  1318   852.67           0.65            0.48
bbb_4k.csv          197    606.86           3.08            2.21
bbb.csv             1100   298.62           0.27            0.11
bbb_1080p.csv       1018   656.00           0.64            0.48
```
