use strict;
use warnings;

package P;
our $x = 1;
sub get { return $x; }
package main;
$P::x = 2;
print P::get(), "|", $P::x, "\n";

package Q;
our @list = (1, 2);
our %map = (a => 3);
sub list_sum {
    my $s = 0;
    $s += $_ for @list;
    return $s;
}
sub map_get { return $map{a}; }
package main;
print Q::list_sum(), "|", Q::map_get(), "\n";
