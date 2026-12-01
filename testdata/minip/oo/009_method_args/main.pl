use strict;
use warnings;

{
    package Calc;
    sub new { bless {}, shift }
    sub add {
        my ($self, @n) = @_;
        my $s = 0;
        $s += $_ for @n;
        return $s;
    }
}
my $c = Calc->new;
print $c->add(1, 2, 3), "\n";
