use strict;
use warnings;

{
    package A;
    sub new { bless {}, shift }
    sub who { "A" }
}
{
    package B;
    @B::ISA = qw(A);
    sub who { "B" }
}
{
    package C;
    @C::ISA = qw(B);
}
my $c = C->new;
print ref($c), "|", $c->who, "\n";
