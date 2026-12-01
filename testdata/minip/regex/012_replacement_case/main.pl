use strict;
use warnings;

my $s = "abc";
$s =~ s/(abc)/\U$1/;
print "$s\n";
my $t = "ABC";
$t =~ s/(ABC)/\L$1/;
print "$t\n";
