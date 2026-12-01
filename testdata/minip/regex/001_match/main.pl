use strict;
use warnings;

my $s = "abc123def456";
if ($s =~ /(\d+)/) {
    print "$1|$&|$`|$'|$+\n";
}
if ($s =~ /(\d+)(\D+)(\d+)/) {
    print "$1,$2,$3\n";
}
my ($x, $y) = $s =~ /(\d+)\D+(\d+)/;
print "$x,$y\n";
my @all = $s =~ /(\d+)/g;
print join(",", @all), "\n";
if ($s =~ /(b)(c)/) {
    my @st = @-;
    my @en = @+;
    print "$st[1],$en[1],$st[2],$en[2]\n";
}
