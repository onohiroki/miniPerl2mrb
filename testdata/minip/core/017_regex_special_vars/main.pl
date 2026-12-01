use strict;
use warnings;

my $s = "abc123def";
if ($s =~ /(\d+)/) {
    print "$1|$&|$`|$'|$+\n";
}
my $t = "x=10 y=20";
while ($t =~ /(\w+)=(\d+)/g) {
    print "$1:$2\n";
}
my $u = "foo";
$u =~ s/o/O/g;
print "$u\n";
my $n = ($s =~ /(\d+)/);
print "$n\n";
