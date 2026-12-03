my @a = sort { $a <=> $b } (3, 1, 2);
print "@a\n";
my @b = sort { $b cmp $a } "c", "a", "b";
print "@b\n";
my @c = map { $_ * 2 } 1, 2, 3;
print "@c\n";
my @d = grep { $_ > 1 } 1, 2, 3;
print "@d\n";
