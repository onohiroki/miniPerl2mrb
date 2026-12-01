use strict;
use warnings;

{
    package A;
    sub who { "A" }
    sub a { "a" }
}
{
    package B;
    sub who { "B" }
    sub b { "b" }
}
{
    package C;
    @C::ISA = qw(A B);
}
my $c = bless {}, "C";
print $c->who, "|", $c->a, "|", $c->b, "\n";
