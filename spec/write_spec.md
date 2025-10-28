# write_sec

Take an ELF file as an argument and a sections name.

Optionally it takes a binary value (as a hex string).

The tool must load the ELF file, check that the section this
the given name exists and write the value to the section.

If the value was not given, simply zero out the section.

If the section size is smaller than the given value, fail.

If the section size is bigger than the given value, write the
value to the beggining of the section and zero out the rest.
