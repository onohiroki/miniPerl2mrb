use strict;
use warnings;
use lib "lib";
use Child;
my $c = Child->new("c");
print ref($c), "|", $c->name, "|", $c->greet, "\n";
