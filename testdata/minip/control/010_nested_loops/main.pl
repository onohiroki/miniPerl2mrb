use strict;
use warnings;

my @out;
for my $i (1..2) {
    for my $j (1..3) {
        next if $j == 2;
        push @out, "$i$j";
    }
}
print join(",", @out), "\n";

my $i = 0;
while ($i < 3) {
    my $j = 0;
    while ($j < 2) {
        print "$i$j ";
        $j++;
    }
    $i++;
}
print "\n";
