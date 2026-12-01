use strict;
use warnings;

{
    package Base;
    sub new { bless { name => $_[1] }, $_[0] }
    sub name { $_[0]->{name} }
    sub greet { "base:" . $_[0]->name }
}
{
    package Child;
    @Child::ISA = qw(Base);
    sub greet { "child:" . $_[0]->name }
}
my $c = Child->new("x");
print ref($c), "|", $c->name, "|", $c->greet, "\n";
my $b = Base->new("y");
print $b->greet, "\n";
