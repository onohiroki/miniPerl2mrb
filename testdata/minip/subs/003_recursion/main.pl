use strict;
use warnings;

sub fact {
    my $n = shift;
    return 1 if $n <= 1;
    return $n * fact($n - 1);
}
print fact(5), "\n";

sub fib {
    my $n = shift;
    return $n if $n < 2;
    return fib($n - 1) + fib($n - 2);
}
print fib(7), "\n";
