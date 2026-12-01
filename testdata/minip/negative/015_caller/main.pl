use strict;
use warnings;
sub f { return caller(); }
print f();
