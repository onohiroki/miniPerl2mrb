use strict;
use warnings;

OUTER: for my $i (1..3) {
    for my $j (1..3) {
        next OUTER if $j == 2;
        print "$i$j\n";
    }
}
LAST: for my $i (1..3) {
    last LAST if $i == 2;
    print "L$i\n";
}
my $n = 0;
while (1) {
    $n++;
    next if $n == 1;
    last if $n == 3;
    print "n$n\n";
}
print "done\n";

my $n2 = 0;
my $redone = 0;
my @out;
while ($n2 < 3) {
    $n2++;
    if ($n2 == 2 && !$redone) {
        $redone = 1;
        push @out, "redo";
        redo;
    }
    push @out, $n2;
}
print join(",", @out), "\n";
