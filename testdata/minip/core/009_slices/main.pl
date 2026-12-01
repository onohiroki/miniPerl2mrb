use strict;
use warnings;

my @a = (10, 20, 30, 40);
my $r = \@a;
print join(",", @$r[1, 2]), "\n";
@$r[1, 2] = (21, 31);
print join(",", @a), "\n";
my @sub = @$r[0..1];
print join(",", @sub), "\n";
my @idx = (0, 2);
print join(",", @a[@idx]), "\n";
my @b = (1, 2, 3);
for my $v (@b) { $v *= 10; }
print join(",", @b), "\n";
my @src = (1, 2, 3);
my @dst = map { $_ * 2 } @src;
print join(",", @dst), "\n";
my @picked = grep { $_ > 1 } @src;
print join(",", @picked), "\n";
print $#{$r}, "|", $#$r, "\n";
