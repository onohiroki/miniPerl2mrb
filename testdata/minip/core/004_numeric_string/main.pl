use strict;
use warnings;

print(("10" == 10) ? "num-eq\n" : "num-ne\n");
print(("10" eq "10") ? "str-eq\n" : "str-ne\n");
print(("abc" == 0) ? "coerce\n" : "nocoerce\n");
print 7 / 2, "\n";
print 7 % 3, "\n";
print 2 ** 5, "\n";
print "ab" x 3, "\n";
print join(",", 1..4), "\n";
print 1.0 + 2, "\n";
print "x" . 1 . "y", "\n";
print(("b" cmp "a"), "\n");
