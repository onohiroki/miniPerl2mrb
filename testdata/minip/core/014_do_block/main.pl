use strict;
use warnings;

my $x = do {
    my $a = 2;
    my $b = 3;
    $a * $b;
};
print "$x\n";
my $i = 0;
my $sum = 0;
do {
    $sum += $i;
    $i++;
} while ($i < 5);
print "$sum\n";
my @vals = do { (1, 2, 3) };
print join(",", @vals), "\n";
