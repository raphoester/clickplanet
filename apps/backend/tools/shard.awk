# Keep a package on its runner when another package is added or deleted.
BEGIN {
    split(shard, s, "/")
    if (shard !~ /^[1-9][0-9]*\/[1-9][0-9]*$/ || s[1]+0 > s[2]+0) {
        print "expected SHARD=i/n, 1 <= i <= n" > "/dev/stderr"
        exit 1
    }
    chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_/."
}

# Shard 1 runs this command uncached, separately.
$0 == "github.com/raphoester/clickplanet.lol-backend/cmd/api" { next }
{
    h = 0
    for (i = 1; i <= length($0); i++)
        h = (h * 41 + index(chars, substr($0, i, 1))) % 1000003
    if (h % s[2] == s[1] - 1) print
}
