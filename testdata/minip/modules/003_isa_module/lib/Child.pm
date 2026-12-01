package Child;
use strict;
use warnings;
use Base;
@Child::ISA = qw(Base);
sub greet { "child:" . $_[0]->name }
1;
