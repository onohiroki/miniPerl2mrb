use strict;
use warnings;
sub f {
    state $x = 0;
    return ++$x;
}
print f();
