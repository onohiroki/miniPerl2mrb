my @a = (1, 2, 3);
print "[@a]\n";
print "x@a" . "y\n";

my @empty = ();
print "[@empty]\n";

my @with_undef = (1, undef, 3);
print "[@with_undef]\n";

my @spaces = ("a b", "c d");
print "[@spaces]\n";

my @one = (42);
print "[@one]\n";
