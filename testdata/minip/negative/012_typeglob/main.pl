use strict;
use warnings;
sub bar { 1 }
*foo = \&bar;
