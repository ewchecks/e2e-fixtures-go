package fixture;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.io.ByteArrayInputStream;
import java.nio.charset.StandardCharsets;
import org.junit.jupiter.api.Test;

class ConfigLoaderTest {
    @Test
    void loadsTypedConfig() {
        var in = new ByteArrayInputStream("name: demo\nport: 8080\n".getBytes(StandardCharsets.UTF_8));
        AppConfig c = ConfigLoader.load(in);
        assertEquals("demo", c.getName());
        assertEquals(8080, c.getPort());
    }
}
