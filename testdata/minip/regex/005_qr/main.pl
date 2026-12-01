use strict;
use warnings;

my $re = qr/(\d+)/;
my $s = "x123y";
if ($s =~ $re) {
    print "$1\n";
}
my $re2 = qr/abc/i;
print(("ABC" =~ $re2) ? "match\n" : "no\n");
