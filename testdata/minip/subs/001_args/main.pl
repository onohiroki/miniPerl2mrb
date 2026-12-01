use strict;
use warnings;

sub f {
    my $n = shift;
    my $x = shift;
    print "$n,$x,", join(",", @_), "\n";
}
f(1, 2, 3, 4);

sub g { $_[0]++; }
my $v = 5;
g($v);
print "$v\n";

sub h {
    my ($a, $b) = @_;
    ($a, $b) = ($b, $a);
    print "$a,$b\n";
}
h(1, 2);

sub arr {
    my @a = @_;
    print join(",", @a), "\n";
}
arr(3, 4, 5);
